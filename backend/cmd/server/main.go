package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/auditpipeline"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/config"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/database"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/handlers"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/repository"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/scheduler"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Try to load .env from different possible paths
	envPaths := []string{".env", "../.env", "../../.env"}
	envLoaded := false
	for _, path := range envPaths {
		if err := godotenv.Load(path); err == nil {
			envLoaded = true
			break
		}
	}
	if !envLoaded {
		log.Println("No .env file found, relying on environment variables")
	}

	cfg, err := config.Load(config.OS())
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}

	if cfg.GINMode != "" {
		gin.SetMode(cfg.GINMode)
	}
	// Structured logging for all workers/scheduler/DB events.
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))

	if cfg.PSIAPIKey == "" {
		slog.Warn("PSI_API_KEY is not set; Google API requests will be rate-limited")
	}

	db, cleanup, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer func() {
		if err := cleanup(); err != nil {
			log.Printf("Failed to cleanup DB connection: %v", err)
		}
	}()

	if err := database.Migrate(db); err != nil {
		log.Fatalf("Failed to apply migrations: %v", err)
	}

	// Setup Repositories
	urlRepo := repository.NewURLRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	settingRepo := repository.NewSettingRepository(db)

	// Setup Services
	psiService := services.NewPSIService(cfg.PSIAPIKey, settingRepo)

	// Recover audit runs left half-finished by a previous process (crash or
	// deploy). Without this the scheduler skips URLs that have a stale
	// pending/running run forever.
	if _, err := database.RecoverStaleRuns(db, 30*time.Minute); err != nil {
		log.Fatalf("Failed to recover stale audit runs: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Audit execution pipeline: owns the job queue, worker pool, retries and
	// run persistence. Handlers and scheduler only submit runs to it.
	auditPipeline := auditpipeline.New(urlRepo, auditRepo, psiService, cfg.WorkerConcurrency)
	go auditPipeline.Run(ctx)

	// Setup Handlers
	urlHandler := handlers.NewURLHandler(urlRepo, settingRepo)
	auditHandler := handlers.NewAuditHandler(auditRepo, auditPipeline)
	settingsHandler := handlers.NewSettingsHandler(settingRepo, cfg)

	// Setup Router
	router := gin.Default()
	// Do NOT trust X-Forwarded-For from arbitrary clients: gin's default
	// trusted-proxies set covers 0.0.0.0/0, which lets anyone spoof their IP
	// and bypass the per-IP rate limiter. Only our reverse proxy (nginx) may
	// set forwarded headers, so no proxy is trusted by default.
	_ = router.SetTrustedProxies(nil)
	router.Use(handlers.RequestIDMiddleware())
	router.Use(handlers.CORSMiddleware(cfg.AllowedOrigins))

	// Routes
	router.GET("/health", func(c *gin.Context) {
		// Short timeout for external dependency checks
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		dbErr := db.WithContext(ctx).Exec("SELECT 1").Error
		psiErr := psiService.CheckAPI(ctx)

		if dbErr != nil || psiErr != nil {
			details := gin.H{}
			if dbErr != nil {
				slog.Error("health check: db unreachable", "error", dbErr)
				details["database"] = "unhealthy"
			}
			if psiErr != nil {
				slog.Error("health check: psi api unreachable", "error", psiErr)
				details["psi_api"] = "unhealthy"
			}
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "dependencies": details})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := router.Group("/api/v1")
	api.Use(handlers.AuthRequired(cfg.APIToken))
	{
		api.POST("/urls", urlHandler.Create)
		api.GET("/urls", urlHandler.List)
		api.GET("/urls/:id", urlHandler.Get)
		api.PUT("/urls/:id", urlHandler.Update)
		api.DELETE("/urls/:id", urlHandler.Delete)

		// Aggressive per-IP limit on the expensive path that burns the
		// (shared) PSI quota; the 503 queue-full path already guards the
		// in-process queue but not the upstream Google quota.
		api.POST("/urls/:id/audits", handlers.RateLimit(6, 60), auditHandler.TriggerAudit)
		api.GET("/urls/:id/audits", auditHandler.GetAuditHistory)
		api.GET("/audits/:id", auditHandler.GetAuditDetail)
		api.GET("/audits", auditHandler.GetGlobalAuditHistory)

		api.GET("/settings", settingsHandler.Get)
		api.PUT("/settings", settingsHandler.Update)
	}

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.AppPort),
		Handler: router,
	}

	// Setup Job Scheduler
	// The scheduler finds due URLs and submits them to the audit pipeline
	appScheduler := scheduler.New(urlRepo, db, auditPipeline, 1*time.Minute)
	appScheduler.SetRetentionDays(cfg.RetentionDays)
	appScheduler.Start()
	slog.Info("scheduler started", "tick_interval", "1m", "retention_days", cfg.RetentionDays)

	// Graceful shutdown
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()
	slog.Info("server listening", "port", cfg.AppPort)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("shutting down server...")

	cancel() // Stop worker goroutines
	appScheduler.Stop()
	slog.Info("scheduler stopped")

	ctxTimeout, cancelTimeout := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelTimeout()

	if err := srv.Shutdown(ctxTimeout); err != nil {
		log.Fatal("Server Shutdown:", err)
	}

	slog.Info("server exiting")
}
