package handlers

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/yourhandle/seo-checker/internal/database"
	"github.com/yourhandle/seo-checker/internal/models"
	"github.com/yourhandle/seo-checker/internal/services"
	"gorm.io/gorm"
)

// flakeyPSIService returns services.ErrRateLimited for the first `failures`
// calls and a successful result afterwards. Call-count is the observable
// signal for how many attempts processAuditJob actually made.
type flakeyPSIService struct {
	mu       sync.Mutex
	calls    int
	failures int
}

func (s *flakeyPSIService) RunAudit(ctx context.Context, _ string, _ string) (*models.AuditRun, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	if s.calls <= s.failures {
		return nil, services.ErrRateLimited
	}
	val := 90.0
	return &models.AuditRun{
		PerformanceScore:   &val,
		AccessibilityScore: &val,
		BestPracticesScore: &val,
		SEOScore:           &val,
		Status:             "done",
	}, nil
}

func (s *flakeyPSIService) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

func connectTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set — skipping integration test")
	}
	db, cleanup, err := database.Connect(dsn)
	if err != nil {
		t.Skipf("postgres unavailable (%v) — skipping integration test", err)
	}
	t.Cleanup(func() { cleanup() })
	db.Exec("TRUNCATE urls, audit_runs CASCADE")
	if err := database.Migrate(db); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	return db
}

func seedRetryURL(t *testing.T, db *gorm.DB) (models.URL, models.AuditRun) {
	t.Helper()
	u := models.URL{
		ID:                   uuid.New(),
		Label:                "Retry",
		URL:                  "https://retry.example.com",
		CheckIntervalMinutes: 1440,
		IsActive:             true,
	}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	run := models.AuditRun{
		ID:          uuid.New(),
		URLID:       u.ID,
		TriggeredAt: time.Now(),
		Status:      "pending",
		Source:      "manual",
	}
	if err := db.Create(&run).Error; err != nil {
		t.Fatal(err)
	}
	return u, run
}

// TestProcessAuditJobRetriesRateLimit checks that a transient Google 429 does
// not fail the run: processAuditJob must retry and eventually land on "done".
// The backoff slice is shortened here so the test stays fast.
func TestProcessAuditJobRetriesRateLimit(t *testing.T) {
	db := connectTestDB(t)
	svc := &flakeyPSIService{failures: 2}
	old := rateLimitBackoff
	rateLimitBackoff = []time.Duration{time.Millisecond, time.Millisecond}
	t.Cleanup(func() { rateLimitBackoff = old })

	u, run := seedRetryURL(t, db)
	processAuditJob(db, svc, AuditJob{AuditRunID: run.ID, URLID: u.ID, URL: u.URL})

	var got models.AuditRun
	if err := db.First(&got, "id = ?", run.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.Status != "done" {
		t.Fatalf("expected status done after retry, got %s (error: %v)", got.Status, got.ErrorMessage)
	}
	if svc.callCount() != 3 {
		t.Errorf("expected 3 PSI calls (2 rate-limited + 1 success), got %d", svc.callCount())
	}
}

// TestProcessAuditJobFailsAfterRateLimitExhausted pins the failure path: when
// every attempt is rate-limited the run must be failed after exactly
// maxAuditAttempts calls — bounded, not infinite.
func TestProcessAuditJobFailsAfterRateLimitExhausted(t *testing.T) {
	db := connectTestDB(t)
	svc := &flakeyPSIService{failures: 999}
	old := rateLimitBackoff
	rateLimitBackoff = []time.Duration{time.Millisecond, time.Millisecond}
	t.Cleanup(func() { rateLimitBackoff = old })

	u, run := seedRetryURL(t, db)
	processAuditJob(db, svc, AuditJob{AuditRunID: run.ID, URLID: u.ID, URL: u.URL})

	var got models.AuditRun
	if err := db.First(&got, "id = ?", run.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.Status != "failed" {
		t.Fatalf("expected status failed after retries exhausted, got %s", got.Status)
	}
	if got.ErrorMessage == nil || !strings.Contains(*got.ErrorMessage, "rate") {
		t.Errorf("expected error message mentioning rate limit, got %v", got.ErrorMessage)
	}
	if svc.callCount() != maxAuditAttempts {
		t.Errorf("expected exactly %d PSI calls, got %d", maxAuditAttempts, svc.callCount())
	}
}
