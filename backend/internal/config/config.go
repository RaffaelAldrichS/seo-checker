package config

import (
	"fmt"
	"os"
	"strconv"
)

const (
	DefaultWorkerConcurrency = 4
	DefaultRetentionDays     = 30
)

// Config holds the validated runtime configuration, loaded from environment
// variables (or a .env file by the caller).
type Config struct {
	AppEnv            string
	AppPort           string
	DatabaseURL       string
	PSIAPIKey         string
	APIToken          string
	AllowedOrigins    string
	WorkerConcurrency int
	RetentionDays     int
	GINMode           string
}

// Load reads environment variables through getenv, applies defaults, and
// validates the result. Missing DATABASE_URL is always an error. In
// production, API_TOKEN is required: without it the API would run open.
func Load(getenv func(string) string) (*Config, error) {
	cfg := &Config{
		AppEnv:         getenv("APP_ENV"),
		AppPort:        getenv("APP_PORT"),
		DatabaseURL:    getenv("DATABASE_URL"),
		PSIAPIKey:      getenv("PSI_API_KEY"),
		APIToken:       getenv("API_TOKEN"),
		AllowedOrigins: getenv("ALLOWED_ORIGINS"),
		GINMode:        getenv("GIN_MODE"),
	}

	// Defaults
	if cfg.AppEnv == "" {
		cfg.AppEnv = "development"
	}
	if cfg.AppPort == "" {
		cfg.AppPort = "8080"
	}
	cfg.WorkerConcurrency = parsePositiveInt(getenv("WORKER_CONCURRENCY"), DefaultWorkerConcurrency)
	cfg.RetentionDays = parsePositiveInt(getenv("RETENTION_DAYS"), DefaultRetentionDays)
	// No default for AllowedOrigins: when empty, the CORS middleware allows no
	// cross-origin requests (deny by default). Same-origin traffic through the
	// reverse proxy is unaffected. Operators must opt in per origin.
	cfg.AllowedOrigins = getenv("ALLOWED_ORIGINS")

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL must be set")
	}
	if cfg.AppEnv == "production" && cfg.APIToken == "" {
		return nil, fmt.Errorf("API_TOKEN must be set when APP_ENV=production")
	}

	return cfg, nil
}

func parsePositiveInt(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

// OS returns a getenv over the real process environment.
func OS() func(string) string {
	return os.Getenv
}
