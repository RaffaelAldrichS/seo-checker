package database_test

import (
	"os"
	"testing"

	"github.com/yourhandle/seo-checker/internal/database"
	"github.com/yourhandle/seo-checker/internal/models"
	"gorm.io/gorm"
)

func testDB(t *testing.T) (*gorm.DB, func() error) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=123123123 dbname=postgres port=5432 sslmode=disable TimeZone=UTC"
	}
	db, cleanup, err := database.Connect(dsn)
	if err != nil {
		t.Skipf("postgres unavailable (%v) — skipping integration test", err)
	}
	return db, cleanup
}

func TestConnect(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()

	sqlDB, _ := db.DB()
	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("ping failed: %v", err)
	}
}

func TestAutoMigrate(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()

	if err := database.AutoMigrate(db); err != nil {
		t.Fatalf("AutoMigrate: %v", err)
	}

	if !db.Migrator().HasTable(&models.URL{}) {
		t.Error("table 'urls' not created")
	}
	if !db.Migrator().HasTable(&models.AuditRun{}) {
		t.Error("table 'audit_runs' not created")
	}
	if !db.Migrator().HasIndex(&models.AuditRun{}, "idx_audit_runs_url_triggered") {
		t.Error("composite index idx_audit_runs_url_triggered not found")
	}
}

func TestSeed(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()

	if err := database.AutoMigrate(db); err != nil {
		t.Fatalf("AutoMigrate: %v", err)
	}
	if err := database.Seed(db); err != nil {
		t.Fatalf("Seed: %v", err)
	}

	var urlCount int64
	db.Model(&models.URL{}).Count(&urlCount)
	if urlCount == 0 {
		t.Error("expected at least 1 seeded URL")
	}

	var runCount int64
	db.Model(&models.AuditRun{}).Count(&runCount)
	if runCount == 0 {
		t.Error("expected at least 1 seeded AuditRun")
	}
}
