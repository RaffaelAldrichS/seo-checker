package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/yourhandle/seo-checker/internal/database"
	"github.com/yourhandle/seo-checker/internal/handlers"
	"github.com/yourhandle/seo-checker/internal/scheduler"
	"github.com/yourhandle/seo-checker/internal/services"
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

	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		log.Fatal("DATABASE_URL must be set")
	}

	psiApiKey := os.Getenv("PSI_API_KEY")
	if psiApiKey == "" {
		log.Println("WARNING: PSI_API_KEY is not set. Google API requests will be rate-limited.")
	}

	appPort := os.Getenv("APP_PORT")
	if appPort == "" {
		appPort = "8080"
	}

	allowedOrigins := os.Getenv("ALLOWED_ORIGINS")
	if allowedOrigins == "" {
		allowedOrigins = "*"
	}

	apiToken := os.Getenv("API_TOKEN")

	workerConcurrency := int64(4)
	if val, err := strconv.ParseInt(os.Getenv("WORKER_CONCURRENCY"), 10, 64); err == nil && val > 0 {
		workerConcurrency = val
	}

	db, cleanup, err := database.Connect(dbUrl)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer func() {
		if err := cleanup(); err != nil {
			log.Printf("Failed to cleanup DB connection: %v", err)
		}
	}()

	if os.Getenv("APP_ENV") != "production" {
		if err := database.AutoMigrate(db); err != nil {
			log.Fatalf("Failed to auto-migrate database: %v", err)
		}
	}

	// Setup Services
	psiService := services.NewPSIService(psiApiKey)

	// Recover audit runs left half-finished by a previous process (crash or
	// deploy). Without this the scheduler skips URLs that have a stale
	// pending/running run forever.
	if _, err := database.RecoverStaleRuns(db, 30*time.Minute); err != nil {
		log.Fatalf("Failed to recover stale audit runs: %v", err)
	}

	// Setup channels for Job Queue
	jobChan := make(chan handlers.AuditJob, 50)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start Job Worker
	go handlers.StartAuditWorker(ctx, db, psiService, jobChan, workerConcurrency)

	// Setup Handlers
	urlHandler := handlers.NewURLHandler(db)
	auditHandler := handlers.NewAuditHandler(db, psiService, jobChan)

	// Setup Router
	router := gin.Default()
	router.Use(handlers.CORSMiddleware(allowedOrigins))

	// Routes
	router.GET("/health", func(c *gin.Context) {
		if err := db.Exec("SELECT 1").Error; err != nil {
			log.Printf("health: database unreachable: %v", err)
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := router.Group("/api/v1")
	api.Use(handlers.AuthRequired(apiToken))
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
	}

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", appPort),
		Handler: router,
	}

	// Setup Job Scheduler
	// The scheduler finds due URLs and enqueues them into jobChan
	appScheduler := scheduler.New(db, jobChan, 1*time.Minute)
	appScheduler.Start()
	log.Println("Scheduler started")

	// Graceful shutdown
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()
	log.Printf("Server listening on port %s", appPort)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutdown Server ...")

	cancel() // Stop worker goroutines
	appScheduler.Stop()
	log.Println("Scheduler stopped")

	ctxTimeout, cancelTimeout := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelTimeout()

	if err := srv.Shutdown(ctxTimeout); err != nil {
		log.Fatal("Server Shutdown:", err)
	}

	log.Println("Server exiting")
}
