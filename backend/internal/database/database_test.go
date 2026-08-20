package database_test

import (
	"os"
	"testing"
	"time"

	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/database"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/models"
	"github.com/google/uuid"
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
	// Ensure schema exists and start every test from a clean slate so
	// duplicate-key/row-count assertions are deterministic.
	if err := database.Migrate(db); err != nil {
		cleanup()
		t.Fatalf("Migrate in testDB: %v", err)
	}
	if err := db.Exec("TRUNCATE urls, audit_runs CASCADE").Error; err != nil {
		cleanup()
		t.Fatalf("TRUNCATE in testDB: %v", err)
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

func TestMigrateCreatesSchema(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()

	if err := database.Migrate(db); err != nil {
		t.Fatalf("Migrate: %v", err)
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
	if !db.Migrator().HasIndex(&models.AuditRun{}, "uq_audit_runs_inflight") {
		t.Error("partial unique index uq_audit_runs_inflight not found")
	}
}

func TestSeed(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()

	if err := database.Migrate(db); err != nil {
		t.Fatalf("Migrate: %v", err)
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

	if err := database.Migrate(db); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	now := time.Now()
	// One URL per run: the uq_audit_runs_inflight partial unique index allows
	// at most one pending/running run per URL.
	newURL := func(url string) models.URL {
		return models.URL{
			ID:                   uuid.New(),
			Label:                "Stale",
			URL:                  url,
			CheckIntervalMinutes: 1440,
			IsActive:             true,
		}
	}

	freshURL := newURL("https://fresh.example.com")
	stalePendingURL := newURL("https://pending.example.com")
	staleRunningURL := newURL("https://running.example.com")
	doneURL := newURL("https://done.example.com")
	for _, u := range []models.URL{freshURL, stalePendingURL, staleRunningURL, doneURL} {
		if err := db.Create(&u).Error; err != nil {
			t.Fatal(err)
		}
	}

	fresh := models.AuditRun{
		ID:          uuid.New(),
		URLID:       freshURL.ID,
		TriggeredAt: now,
		Status:      "running",
	}
	stalePending := models.AuditRun{
		ID:          uuid.New(),
		URLID:       stalePendingURL.ID,
		TriggeredAt: now.Add(-3 * time.Hour),
		Status:      "pending",
	}
	staleRunning := models.AuditRun{
		ID:          uuid.New(),
		URLID:       staleRunningURL.ID,
		TriggeredAt: now.Add(-4 * time.Hour),
		Status:      "running",
	}
	done := models.AuditRun{
		ID:          uuid.New(),
		URLID:       doneURL.ID,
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
