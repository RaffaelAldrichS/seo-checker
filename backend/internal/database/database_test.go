package database_test

import (
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/yourhandle/seo-checker/internal/database"
	"github.com/yourhandle/seo-checker/internal/models"
	"gorm.io/gorm"
)

func testDB(t *testing.T) (*gorm.DB, func() error) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set — skipping integration test")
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

func TestRecoverStaleRuns(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()

	if err := database.AutoMigrate(db); err != nil {
		t.Fatalf("AutoMigrate: %v", err)
	}

	u := models.URL{
		ID:                   uuid.New(),
		Label:                "Stale",
		URL:                  "https://stale.example.com",
		CheckIntervalMinutes: 1440,
		IsActive:             true,
	}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	fresh := models.AuditRun{
		ID:          uuid.New(),
		URLID:       u.ID,
		TriggeredAt: now,
		Status:      "running",
	}
	stalePending := models.AuditRun{
		ID:          uuid.New(),
		URLID:       u.ID,
		TriggeredAt: now.Add(-3 * time.Hour),
		Status:      "pending",
	}
	staleRunning := models.AuditRun{
		ID:          uuid.New(),
		URLID:       u.ID,
		TriggeredAt: now.Add(-4 * time.Hour),
		Status:      "running",
	}
	done := models.AuditRun{
		ID:          uuid.New(),
		URLID:       u.ID,
		TriggeredAt: now.Add(-5 * time.Hour),
		Status:      "done",
	}
	for _, r := range []models.AuditRun{fresh, stalePending, staleRunning, done} {
		if err := db.Create(&r).Error; err != nil {
			t.Fatal(err)
		}
	}

	maxAge := 30 * time.Minute
	n, err := database.RecoverStaleRuns(db, maxAge)
	if err != nil {
		t.Fatalf("RecoverStaleRuns: %v", err)
	}
	if n != 2 {
		t.Errorf("expected 2 stale runs recovered, got %d", n)
	}

	var failed []models.AuditRun
	if err := db.Where("status = ?", "failed").Find(&failed).Error; err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, f := range failed {
		ids[f.ID.String()] = true
	}
	if !ids[stalePending.ID.String()] || !ids[staleRunning.ID.String()] {
		t.Errorf("stale pending/running runs should be marked failed, got ids %v", ids)
	}

	var freshAfter models.AuditRun
	if err := db.First(&freshAfter, "id = ?", fresh.ID).Error; err != nil {
		t.Fatal(err)
	}
	if freshAfter.Status != "running" {
		t.Errorf("fresh run must stay untouched, got %q", freshAfter.Status)
	}
}
