package config

import (
	"testing"
)

func env(m map[string]string) func(string) string {
	return func(k string) string {
		return m[k]
	}
}

func baseEnv() map[string]string {
	return map[string]string{
		"DATABASE_URL": "host=localhost dbname=seo_checker_test port=5432 sslmode=disable",
	}
}

func TestLoadMissingDatabaseURL(t *testing.T) {
	_, err := Load(env(map[string]string{}))
	if err == nil {
		t.Fatal("expected error when DATABASE_URL missing, got nil")
	}
}

func TestLoadAppliesDefaults(t *testing.T) {
	cfg, err := Load(env(baseEnv()))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.AppEnv != "development" {
		t.Errorf("AppEnv default = %q, want development", cfg.AppEnv)
	}
	if cfg.AppPort != "8080" {
		t.Errorf("AppPort default = %q, want 8080", cfg.AppPort)
	}
	if cfg.WorkerConcurrency != 4 {
		t.Errorf("WorkerConcurrency default = %d, want 4", cfg.WorkerConcurrency)
	}
	if cfg.RetentionDays != 30 {
		t.Errorf("RetentionDays default = %d, want 30", cfg.RetentionDays)
	}
	if cfg.AllowedOrigins != "" {
		t.Errorf("AllowedOrigins default = %q, want empty (deny-all)", cfg.AllowedOrigins)
	}
}

func TestLoadReadsValues(t *testing.T) {
	e := baseEnv()
	e["APP_ENV"] = "production"
	e["APP_PORT"] = "9090"
	e["API_TOKEN"] = "sekret"
	e["PSI_API_KEY"] = "key123"
	e["WORKER_CONCURRENCY"] = "7"
	e["RETENTION_DAYS"] = "15"
	e["ALLOWED_ORIGINS"] = "https://app.example.com"
	e["GIN_MODE"] = "release"

	cfg, err := Load(env(e))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.APIToken != "sekret" {
		t.Errorf("APIToken = %q, want sekret", cfg.APIToken)
	}
	if cfg.WorkerConcurrency != 7 {
		t.Errorf("WorkerConcurrency = %d, want 7", cfg.WorkerConcurrency)
	}
	if cfg.RetentionDays != 15 {
		t.Errorf("RetentionDays = %d, want 15", cfg.RetentionDays)
	}
}

func TestLoadProductionRequiresAPIToken(t *testing.T) {
	e := baseEnv()
	e["APP_ENV"] = "production"
	cfg, err := Load(env(e))
	if err == nil {
		t.Fatal("expected error for production without API_TOKEN, got nil")
	}
	if cfg != nil {
		t.Error("expected nil config on error")
	}
}

func TestLoadProductionWithAPITokenAllowed(t *testing.T) {
	e := baseEnv()
	e["APP_ENV"] = "production"
	e["API_TOKEN"] = "sekret"
	if _, err := Load(env(e)); err != nil {
		t.Fatalf("expected production with token to be valid, got: %v", err)
	}
}

func TestLoadInvalidNumericFallsBack(t *testing.T) {
	e := baseEnv()
	e["WORKER_CONCURRENCY"] = "not-a-number"
	cfg, err := Load(env(e))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.WorkerConcurrency != 4 {
		t.Errorf("WorkerConcurrency fallback = %d, want 4", cfg.WorkerConcurrency)
	}
}
