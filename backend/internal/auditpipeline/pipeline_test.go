package auditpipeline

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/database"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/models"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/repository"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/services"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Mock Repositories wrapping a real DB (integration-style, like the rest of
// the backend tests). The pipeline is exercised through its real adapters;
// only the PSI service is faked.

type mockAuditRepository struct {
	db *gorm.DB
}

func (m *mockAuditRepository) Create(auditRun *models.AuditRun) error {
	return m.db.Create(auditRun).Error
}
func (m *mockAuditRepository) CreateBatch(auditRuns []models.AuditRun) error {
	return m.db.Create(&auditRuns).Error
}
func (m *mockAuditRepository) CountInflightByURLID(urlID uuid.UUID) (int64, error) { return 0, nil }
func (m *mockAuditRepository) GetHistoryByURLID(urlID uuid.UUID, limit, offset int) ([]models.AuditRun, error) {
	return nil, nil
}
func (m *mockAuditRepository) GetGlobalHistory(limit, offset int) ([]models.AuditRun, error) {
	return nil, nil
}
func (m *mockAuditRepository) GetDetailByID(id uuid.UUID, light bool) (*models.AuditRun, error) {
	return nil, nil
}
func (m *mockAuditRepository) ListActive() ([]models.AuditRun, error) { return nil, nil }
func (m *mockAuditRepository) UpdateStatus(id uuid.UUID, status string) error {
	return m.db.Model(&models.AuditRun{}).Where("id = ?", id).Update("status", status).Error
}
func (m *mockAuditRepository) Update(id uuid.UUID, updates models.AuditRun) error {
	return m.db.Model(&models.AuditRun{}).Where("id = ?", id).Updates(updates).Error
}
func (m *mockAuditRepository) UpdateWithMap(id uuid.UUID, updates map[string]interface{}) error {
	return m.db.Model(&models.AuditRun{}).Where("id = ?", id).Updates(updates).Error
}

type mockURLRepository struct {
	db *gorm.DB
}

func (m *mockURLRepository) Create(url *models.URL) error              { return m.db.Create(url).Error }
func (m *mockURLRepository) List() ([]models.URL, error)               { return nil, nil }
func (m *mockURLRepository) ListActive() ([]models.URL, error)         { return nil, nil }
func (m *mockURLRepository) GetByID(id uuid.UUID) (*models.URL, error) { return nil, nil }
func (m *mockURLRepository) Update(url *models.URL) error              { return nil }
func (m *mockURLRepository) Delete(url *models.URL) error              { return nil }
func (m *mockURLRepository) UpdateLastAuditAt(id uuid.UUID, timeStamp interface{}) error {
	return m.db.Model(&models.URL{}).Where("id = ?", id).Update("last_audit_at", timeStamp).Error
}

// okPSIService always returns a successful audit result.
type okPSIService struct{}

func (s *okPSIService) RunAudit(ctx context.Context, _ string, _ string) (*models.AuditRun, error) {
	val := 90.0
	return &models.AuditRun{
		PerformanceScore:   &val,
		AccessibilityScore: &val,
		BestPracticesScore: &val,
		SEOScore:           &val,
		Status:             "done",
	}, nil
}

func (s *okPSIService) CheckAPI(ctx context.Context) error { return nil }

// flakeyPSIService returns services.ErrRateLimited for the first `failures`
// calls and a successful result afterwards. Call-count is the observable
// signal for how many attempts the worker actually made.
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

func (s *flakeyPSIService) CheckAPI(ctx context.Context) error { return nil }

func (s *flakeyPSIService) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

// panicPSIService panics on the first audit call so the worker's recovery
// path can be pinned.
type panicPSIService struct{}

func (s *panicPSIService) RunAudit(ctx context.Context, _ string, _ string) (*models.AuditRun, error) {
	panic("mock psi panic")
}

func (s *panicPSIService) CheckAPI(ctx context.Context) error { return nil }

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

func seedURL(t *testing.T, db *gorm.DB) models.URL {
	t.Helper()
	u := models.URL{
		ID:                   uuid.New(),
		Label:                "Retry",
		URL:                  "https://retry-" + uuid.NewString() + ".example.com",
		CheckIntervalMinutes: 1440,
		IsActive:             true,
	}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	return u
}

func seedPendingRun(t *testing.T, db *gorm.DB, urlID uuid.UUID) models.AuditRun {
	t.Helper()
	run := models.AuditRun{
		ID:          uuid.New(),
		URLID:       urlID,
		TriggeredAt: time.Now(),
		Strategy:    "mobile",
		Status:      "pending",
		Source:      "manual",
	}
	if err := db.Create(&run).Error; err != nil {
		t.Fatal(err)
	}
	return run
}

func waitForStatus(t *testing.T, db *gorm.DB, runID uuid.UUID, want string) *models.AuditRun {
	t.Helper()
	for i := 0; i < 100; i++ {
		var run models.AuditRun
		if err := db.First(&run, "id = ?", runID).Error; err != nil {
			t.Fatalf("fetch run: %v", err)
		}
		if run.Status == want {
			return &run
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for run %s to reach status %q", runID, want)
	return nil
}

// TestRunJobRetriesRateLimit checks that a transient Google 429 does not fail
// the run: the worker must retry and eventually land on "done". The backoff
// slice is shortened here so the test stays fast.
func TestRunJobRetriesRateLimit(t *testing.T) {
	db := connectTestDB(t)
	svc := &flakeyPSIService{failures: 2}
	p := &Pipeline{
		auditRepo: &mockAuditRepository{db: db},
		urlRepo:   &mockURLRepository{db: db},
		psi:       svc,
	}

	old := retryBackoff
	retryBackoff = []time.Duration{time.Millisecond, time.Millisecond}
	t.Cleanup(func() { retryBackoff = old })

	u := seedURL(t, db)
	run := seedPendingRun(t, db, u.ID)
	p.runJob(job{auditRunID: run.ID, urlID: u.ID, targetURL: u.URL, strategy: "mobile"})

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

// TestRunJobFailsAfterRateLimitExhausted pins the failure path: when every
// attempt is rate-limited the run must be failed after exactly maxAttempts
// calls — bounded, not infinite.
func TestRunJobFailsAfterRateLimitExhausted(t *testing.T) {
	db := connectTestDB(t)
	svc := &flakeyPSIService{failures: 999}
	p := &Pipeline{
		auditRepo: &mockAuditRepository{db: db},
		urlRepo:   &mockURLRepository{db: db},
		psi:       svc,
	}
	old := retryBackoff
	retryBackoff = []time.Duration{time.Millisecond, time.Millisecond}
	t.Cleanup(func() { retryBackoff = old })

	u := seedURL(t, db)
	run := seedPendingRun(t, db, u.ID)
	p.runJob(job{auditRunID: run.ID, urlID: u.ID, targetURL: u.URL, strategy: "mobile"})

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
	if svc.callCount() != maxAttempts {
		t.Errorf("expected exactly %d PSI calls, got %d", maxAttempts, svc.callCount())
	}
}

// TestRunJobRecoversFromPanic pins the recovery contract: a panicking PSI
// service must not kill the worker nor leave the run stuck in-flight; the run
// is marked failed with a crash message.
func TestRunJobRecoversFromPanic(t *testing.T) {
	db := connectTestDB(t)
	p := &Pipeline{
		auditRepo: &mockAuditRepository{db: db},
		urlRepo:   &mockURLRepository{db: db},
		psi:       &panicPSIService{},
	}

	u := seedURL(t, db)
	run := seedPendingRun(t, db, u.ID)
	p.runJob(job{auditRunID: run.ID, urlID: u.ID, targetURL: u.URL, strategy: "mobile"})

	failed := waitForStatus(t, db, run.ID, "failed")
	if failed.ErrorMessage == nil || !strings.Contains(*failed.ErrorMessage, "crashed") {
		t.Errorf("expected failure message about worker crash, got %v", failed.ErrorMessage)
	}
}

func newRealPipeline(t *testing.T, psi services.PSIService, pool int) (*Pipeline, *gorm.DB) {
	t.Helper()
	db := connectTestDB(t)
	p := New(repository.NewURLRepository(db), repository.NewAuditRepository(db), psi, pool)
	return p, db
}

// TestSubmitMapsOutcomes drives the Submit seam end-to-end: pending run
// creation, per-strategy dedup via the DB unique index, not-found and
// queue-full rejection.
func TestSubmitMapsOutcomes(t *testing.T) {
	p, db := newRealPipeline(t, &okPSIService{}, 1)
	ctx := context.Background()
	u := seedURL(t, db)

	t.Run("creates pending run", func(t *testing.T) {
		run, err := p.Submit(ctx, u.ID, "mobile", SourceManual)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if run.Status != "pending" {
			t.Errorf("expected pending, got %s", run.Status)
		}
		if run.Source != SourceManual {
			t.Errorf("expected source %q, got %q", SourceManual, run.Source)
		}
		if run.URLID != u.ID {
			t.Errorf("expected url_id %s, got %s", u.ID, run.URLID)
		}
		var got models.AuditRun
		if err := db.First(&got, "id = ?", run.ID).Error; err != nil {
			t.Fatalf("run not persisted: %v", err)
		}
	})

	t.Run("per-strategy dedup", func(t *testing.T) {
		p, db := newRealPipeline(t, &okPSIService{}, 1)
		u := seedURL(t, db)

		if _, err := p.Submit(ctx, u.ID, "mobile", SourceManual); err != nil {
			t.Fatalf("first submit: %v", err)
		}
		_, err := p.Submit(ctx, u.ID, "mobile", SourceManual)
		if !errors.Is(err, ErrInProgress) {
			t.Errorf("expected ErrInProgress for duplicate mobile, got %v", err)
		}
		if _, err := p.Submit(ctx, u.ID, "desktop", SourceManual); err != nil {
			t.Errorf("desktop strategy must not be blocked by in-flight mobile: %v", err)
		}
	})

	t.Run("unknown url maps to ErrURLNotFound", func(t *testing.T) {
		_, err := p.Submit(ctx, uuid.New(), "mobile", SourceManual)
		if !errors.Is(err, ErrURLNotFound) {
			t.Errorf("expected ErrURLNotFound, got %v", err)
		}
	})

	t.Run("queue full maps to ErrQueueFull", func(t *testing.T) {
		old := queueCapacity
		queueCapacity = 0
		t.Cleanup(func() { queueCapacity = old })

		// The queue channel is sized when the pipeline is constructed, so the
		// capacity must be reduced before New, not after.
		p, db := newRealPipeline(t, &okPSIService{}, 1)
		u := seedURL(t, db)
		_, err := p.Submit(ctx, u.ID, "mobile", SourceManual)
		if !errors.Is(err, ErrQueueFull) {
			t.Fatalf("expected ErrQueueFull, got %v", err)
		}
		// The rejected run is recorded as failed so a retry sees a terminal
		// state, never a phantom pending run.
		var got models.AuditRun
		if err := db.Order("created_at desc").First(&got, "url_id = ?", u.ID).Error; err != nil {
			t.Fatalf("fetch rejected run: %v", err)
		}
		if got.Status != "failed" {
			t.Errorf("expected rejected run marked failed, got %s", got.Status)
		}
	})
}
