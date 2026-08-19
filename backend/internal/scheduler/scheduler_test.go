package scheduler_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/yourhandle/seo-checker/internal/database"
	"github.com/yourhandle/seo-checker/internal/handlers"
	"github.com/yourhandle/seo-checker/internal/models"
	"github.com/yourhandle/seo-checker/internal/scheduler"
	"gorm.io/datatypes"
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
	// Fresh schema + clean slate per test so duplicate-key and row-count
	// assertions stay deterministic.
	if err := database.Migrate(db); err != nil {
		cleanup()
		t.Fatalf("Migrate in testDB: %v", err)
	}
	if err := db.Exec("TRUNCATE urls, audit_runs CASCADE").Error; err != nil {
		cleanup()
		t.Fatalf("TRUNCATE in testDB: %v", err)
	}
	t.Cleanup(func() {
		db.Exec("TRUNCATE urls, audit_runs CASCADE")
		cleanup()
	})
	return db, cleanup
}

func TestStartStop(t *testing.T) {
	jobChan := make(chan handlers.AuditJob, 10)

	// Use a mock scheduler that doesn't need a real DB
	// We test the goroutine lifecycle by verifying Start/Stop completes without hanging
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	s := scheduler.New(nil, jobChan, 1*time.Second)
	s.Start()

	// Let it run a few ticks
	time.Sleep(100 * time.Millisecond)

	// Stop should not block forever
	done := make(chan struct{})
	go func() {
		s.Stop()
		close(done)
	}()

	select {
	case <-done:
		// OK — Stop returned in time
	case <-time.After(3 * time.Second):
		t.Fatal("Stop did not return within timeout — goroutine leak detected")
	}

	_ = ctx
}

func TestTickFindsDueURLs(t *testing.T) {
	db, _ := testDB(t)
	jobChan := make(chan handlers.AuditJob, 50)

	s := scheduler.New(db, jobChan, 1*time.Minute)

	// Create a URL that is due (last_audit_at = 2 hours ago)
	lastAudit := time.Now().Add(-2 * time.Hour)
	urlObj := models.URL{
		ID:                   uuid.New(),
		Label:                "Due URL",
		URL:                  "https://example.com",
		CheckIntervalMinutes: 60,
		IsActive:             true,
		LastAuditAt:          &lastAudit,
	}
	db.Create(&urlObj)

	// Create a URL that is NOT due (just checked)
	recentAudit := time.Now().Add(-10 * time.Minute)
	recentURL := models.URL{
		ID:                   uuid.New(),
		Label:                "Not Due URL",
		URL:                  "https://notdue.com",
		CheckIntervalMinutes: 60,
		IsActive:             true,
		LastAuditAt:          &recentAudit,
	}
	db.Create(&recentURL)

	// Run tick
	s.Tick()

	// Only the due URL should be enqueued
	select {
	case job := <-jobChan:
		if job.URLID != urlObj.ID {
			t.Errorf("expected job for %s, got %s", urlObj.ID, job.URLID)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no job received from channel")
	}

	// Channel should be empty (no job for recentURL)
	select {
	case <-jobChan:
		t.Error("unexpected job in channel for non-due URL")
	default:
		// OK
	}
}

func TestTickPreventsDoubleSchedule(t *testing.T) {
	db, _ := testDB(t)
	jobChan := make(chan handlers.AuditJob, 50)

	s := scheduler.New(db, jobChan, 1*time.Minute)

	// Create a URL that is due
	urlObj := models.URL{
		ID:                   uuid.New(),
		Label:                "Double Schedule URL",
		URL:                  "https://example.com",
		CheckIntervalMinutes: 60,
		IsActive:             true,
	}
	db.Create(&urlObj)

	// Insert a pending audit run for this URL
	auditRun := models.AuditRun{
		ID:          uuid.New(),
		URLID:       urlObj.ID,
		TriggeredAt: time.Now(),
		Status:      "pending",
		Source:      "api",
	}
	db.Create(&auditRun)

	// Run tick
	s.Tick()

	// No job should be enqueued because there's already a pending run
	select {
	case job := <-jobChan:
		t.Errorf("unexpected job enqueued for URL with pending audit: %v", job)
	default:
		// OK — no job enqueued
	}
}

func TestTickSkipsInactiveURLs(t *testing.T) {
	db, _ := testDB(t)
	jobChan := make(chan handlers.AuditJob, 50)

	s := scheduler.New(db, jobChan, 1*time.Minute)

	// Create an inactive URL that would be due if active
	urlObj := models.URL{
		ID:                   uuid.New(),
		Label:                "Inactive URL",
		URL:                  "https://inactive.com",
		CheckIntervalMinutes: 60,
		IsActive:             false,
	}
	db.Create(&urlObj)

	// GORM's default:true tag omits zero-value IsActive on INSERT (DB default applies),
	// so force the column explicitly to guarantee the URL is inactive.
	db.Model(&models.URL{}).Where("id = ?", urlObj.ID).Update("is_active", false)

	s.Tick()

	select {
	case <-jobChan:
		t.Error("unexpected job enqueued for inactive URL")
	default:
		// OK
	}
}

func TestTickPrunesOldRawJSON(t *testing.T) {
	db, _ := testDB(t)
	jobChan := make(chan handlers.AuditJob, 50)

	s := scheduler.New(db, jobChan, 1*time.Minute)
	s.SetRetentionDays(30)

	u := models.URL{
		ID:                   uuid.New(),
		Label:                "Prune URL",
		URL:                  "https://prune-me.com",
		CheckIntervalMinutes: 60,
		IsActive:             true,
	}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}

	oldRun := models.AuditRun{
		ID:          uuid.New(),
		URLID:       u.ID,
		TriggeredAt: time.Now().Add(-40 * 24 * time.Hour),
		Status:      "done",
		Source:      "api",
		RawJSON:     datatypes.JSON(`{"lhr": true}`),
	}
	if err := db.Create(&oldRun).Error; err != nil {
		t.Fatal(err)
	}

	s.Tick()

	var after models.AuditRun
	if err := db.First(&after, "id = ?", oldRun.ID).Error; err != nil {
		t.Fatal(err)
	}
	if len(after.RawJSON) != 0 {
		t.Errorf("expected old run raw_json pruned to NULL, got %q", after.RawJSON)
	}
}
