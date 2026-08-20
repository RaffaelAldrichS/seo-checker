package scheduler_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/auditpipeline"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/database"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/models"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/repository"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/scheduler"
	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type dummyPSIService struct{}

func (s *dummyPSIService) RunAudit(ctx context.Context, _ string, _ string) (*models.AuditRun, error) {
	val := 90.0
	return &models.AuditRun{
		PerformanceScore:   &val,
		AccessibilityScore: &val,
		BestPracticesScore: &val,
		SEOScore:           &val,
		Status:             "done",
	}, nil
}

func (s *dummyPSIService) CheckAPI(ctx context.Context) error { return nil }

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
	s := scheduler.New(nil, nil, nil, 1*time.Second)
	s.Start()

	time.Sleep(100 * time.Millisecond)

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
}

func TestTickFindsDueURLs(t *testing.T) {
	db, _ := testDB(t)
	urlRepo := repository.NewURLRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	pipe := auditpipeline.New(urlRepo, auditRepo, &dummyPSIService{}, 2)

	s := scheduler.New(urlRepo, db, pipe, 1*time.Minute)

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

	s.Tick()

	// Both strategies for the due URL should be enqueued as pending runs
	var runs []models.AuditRun
	if err := db.Where("url_id = ?", urlObj.ID).Find(&runs).Error; err != nil {
		t.Fatal(err)
	}
	if len(runs) != 2 {
		t.Errorf("expected 2 runs enqueued for due URL, got %d", len(runs))
	}
	strats := map[string]bool{}
	for _, r := range runs {
		strats[r.Strategy] = true
	}
	if !strats["mobile"] || !strats["desktop"] {
		t.Errorf("expected mobile and desktop strategies, got %v", strats)
	}

	// No runs should be enqueued for the non-due URL
	var recentRuns []models.AuditRun
	if err := db.Where("url_id = ?", recentURL.ID).Find(&recentRuns).Error; err != nil {
		t.Fatal(err)
	}
	if len(recentRuns) != 0 {
		t.Errorf("expected 0 runs for non-due URL, got %d", len(recentRuns))
	}
}

func TestTickPreventsDoubleSchedule(t *testing.T) {
	db, _ := testDB(t)
	urlRepo := repository.NewURLRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	pipe := auditpipeline.New(urlRepo, auditRepo, &dummyPSIService{}, 2)

	s := scheduler.New(urlRepo, db, pipe, 1*time.Minute)

	// Create a URL that is due
	urlObj := models.URL{
		ID:                   uuid.New(),
		Label:                "Double Schedule URL",
		URL:                  "https://example.com",
		CheckIntervalMinutes: 60,
		IsActive:             true,
	}
	db.Create(&urlObj)

	// Insert pending audit runs for BOTH strategies so neither is enqueued
	for _, strategy := range []string{"mobile", "desktop"} {
		auditRun := models.AuditRun{
			ID:          uuid.New(),
			URLID:       urlObj.ID,
			TriggeredAt: time.Now(),
			Strategy:    strategy,
			Status:      "pending",
			Source:      "api",
		}
		db.Create(&auditRun)
	}

	s.Tick()

	// No additional runs should be created
	var count int64
	db.Model(&models.AuditRun{}).Where("url_id = ?", urlObj.ID).Count(&count)
	if count != 2 {
		t.Errorf("expected exactly the 2 pre-existing pending runs, got %d", count)
	}
}

func TestTickSkipsInactiveURLs(t *testing.T) {
	db, _ := testDB(t)
	urlRepo := repository.NewURLRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	pipe := auditpipeline.New(urlRepo, auditRepo, &dummyPSIService{}, 2)

	s := scheduler.New(urlRepo, db, pipe, 1*time.Minute)

	// Create an inactive URL that would be due if active
	urlObj := models.URL{
		ID:                   uuid.New(),
		Label:                "Inactive URL",
		URL:                  "https://inactive.com",
		CheckIntervalMinutes: 60,
		IsActive:             false,
	}
	db.Create(&urlObj)

	// Force the column explicitly to guarantee the URL is inactive
	db.Model(&models.URL{}).Where("id = ?", urlObj.ID).Update("is_active", false)

	s.Tick()

	var count int64
	db.Model(&models.AuditRun{}).Where("url_id = ?", urlObj.ID).Count(&count)
	if count != 0 {
		t.Errorf("expected 0 runs for inactive URL, got %d", count)
	}
}

func TestTickPrunesOldRawJSON(t *testing.T) {
	db, _ := testDB(t)
	urlRepo := repository.NewURLRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	pipe := auditpipeline.New(urlRepo, auditRepo, &dummyPSIService{}, 2)

	s := scheduler.New(urlRepo, db, pipe, 1*time.Minute)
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
