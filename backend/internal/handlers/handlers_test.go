package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourhandle/seo-checker/internal/database"
	"github.com/yourhandle/seo-checker/internal/handlers"
	"github.com/yourhandle/seo-checker/internal/models"
	"gorm.io/gorm"
)

type mockPSIService struct{}

func (m *mockPSIService) RunAudit(ctx context.Context, targetURL string, strategy string) (*models.AuditRun, error) {
	val := 90.0
	return &models.AuditRun{
		PerformanceScore:   &val,
		AccessibilityScore: &val,
		BestPracticesScore: &val,
		SEOScore:           &val,
		Status:             "done",
	}, nil
}

// panicPSIService panics so we can verify the worker recovers and marks the
// run as failed instead of leaving it stuck in-flight forever.
type panicPSIService struct{}

func (m *panicPSIService) RunAudit(ctx context.Context, targetURL string, strategy string) (*models.AuditRun, error) {
	panic("mock psi panic")
}

func setupTestRouter(t *testing.T) (*gin.Engine, *gorm.DB, chan handlers.AuditJob, func()) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set — skipping integration test")
	}

	db, cleanup, err := database.Connect(dsn)
	if err != nil {
		t.Skipf("postgres unavailable (%v) — skipping integration test", err)
	}

	// Clean up tables before tests
	db.Exec("TRUNCATE urls, audit_runs CASCADE")

	if err := database.Migrate(db); err != nil {
		cleanup()
		t.Fatalf("Migrate: %v", err)
	}

	gin.SetMode(gin.TestMode)
	router := gin.Default()

	jobChan := make(chan handlers.AuditJob, 50)
	psiService := &mockPSIService{}

	urlHandler := handlers.NewURLHandler(db)
	auditHandler := handlers.NewAuditHandler(db, psiService, jobChan)

	api := router.Group("/api/v1")
	{
		api.POST("/urls", urlHandler.Create)
		api.GET("/urls", urlHandler.List)
		api.GET("/urls/:id", urlHandler.Get)
		api.PUT("/urls/:id", urlHandler.Update)
		api.DELETE("/urls/:id", urlHandler.Delete)

		api.POST("/urls/:id/audits", auditHandler.TriggerAudit)
		api.GET("/urls/:id/audits", auditHandler.GetAuditHistory)
		api.GET("/audits/:id", auditHandler.GetAuditDetail)
	}

	return router, db, jobChan, func() {
		cleanup()
	}
}

func TestURLHandlers(t *testing.T) {
	router, db, _, cleanup := setupTestRouter(t)
	defer cleanup()

	// 1. Create URL
	t.Run("Create URL", func(t *testing.T) {
		payload := map[string]interface{}{
			"label":                  "Test Label",
			"url":                    "https://example.com",
			"check_interval_minutes": 60,
		}
		body, _ := json.Marshal(payload)
		req, _ := http.NewRequest("POST", "/api/v1/urls", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d", w.Code)
		}

		var createdURL models.URL
		if err := json.Unmarshal(w.Body.Bytes(), &createdURL); err != nil {
			t.Fatal(err)
		}
		if createdURL.Label != "Test Label" || createdURL.URL != "https://example.com" {
			t.Errorf("unexpected response content: %s", w.Body.String())
		}
	})

	// 2. List URLs
	t.Run("List URLs", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/v1/urls", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		var urls []models.URL
		if err := json.Unmarshal(w.Body.Bytes(), &urls); err != nil {
			t.Fatal(err)
		}
		if len(urls) != 1 {
			t.Errorf("expected 1 url, got %d", len(urls))
		}
	})

	// 3. Get URL detail
	var createdID uuid.UUID
	var urlRow struct{ ID uuid.UUID }
	if err := db.Model(&models.URL{}).Select("id").First(&urlRow).Error; err != nil {
		t.Fatal(err)
	}
	createdID = urlRow.ID

	t.Run("Get URL Detail", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/v1/urls/"+createdID.String(), nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
	})

	// 4. Update URL
	t.Run("Update URL", func(t *testing.T) {
		tBool := false
		payload := map[string]interface{}{
			"label":                  "Updated Label",
			"check_interval_minutes": 120,
			"is_active":              &tBool,
		}
		body, _ := json.Marshal(payload)
		req, _ := http.NewRequest("PUT", "/api/v1/urls/"+createdID.String(), bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}

		var updated models.URL
		json.Unmarshal(w.Body.Bytes(), &updated)
		if updated.Label != "Updated Label" || updated.IsActive != false {
			t.Errorf("URL not updated properly")
		}
	})

	// 5. Delete URL
	t.Run("Delete URL", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/api/v1/urls/"+createdID.String(), nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}

		// Ensure it's deleted
		var count int64
		db.Model(&models.URL{}).Count(&count)
		if count != 0 {
			t.Errorf("expected count 0, got %d", count)
		}
	})
}

func TestAuditHandlers(t *testing.T) {
	router, db, jobChan, cleanup := setupTestRouter(t)
	defer cleanup()

	// Seed URL
	testURL := models.URL{
		ID:                   uuid.New(),
		Label:                "Test",
		URL:                  "https://test.com",
		CheckIntervalMinutes: 60,
		IsActive:             true,
	}
	db.Create(&testURL)

	// 1. Trigger Audit
	var auditID uuid.UUID
	t.Run("Trigger Audit (async)", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/v1/urls/"+testURL.ID.String()+"/audits", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusAccepted { // Expect 202
			t.Fatalf("expected 202, got %d", w.Code)
		}

		var run models.AuditRun
		if err := json.Unmarshal(w.Body.Bytes(), &run); err != nil {
			t.Fatal(err)
		}
		if run.Status != "pending" {
			t.Errorf("expected status 'pending', got '%s'", run.Status)
		}
		auditID = run.ID

		// Ensure job was sent to channel
		select {
		case job := <-jobChan:
			if job.URLID != testURL.ID || job.AuditRunID != auditID {
				t.Errorf("mismatch job payload")
			}
		case <-time.After(1 * time.Second):
			t.Error("job not received in channel")
		}
	})

	// 2. Get Audit History
	t.Run("Get Audit History", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/v1/urls/"+testURL.ID.String()+"/audits?limit=10", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}

		var runs []models.AuditRun
		json.Unmarshal(w.Body.Bytes(), &runs)
		if len(runs) != 1 {
			t.Errorf("expected 1 run, got %d", len(runs))
		}
	})

	// 3. Get Audit Detail
	t.Run("Get Audit Detail", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/v1/audits/"+auditID.String(), nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}

		var run models.AuditRun
		json.Unmarshal(w.Body.Bytes(), &run)
		if run.ID != auditID {
			t.Errorf("mismatch audit id")
		}
	})

	// 4. Duplicate trigger while an audit is pending/running is rejected
	t.Run("Duplicate Trigger Rejected", func(t *testing.T) {
		// Force the previous run into a running state so the dedup guard trips.
		if err := db.Model(&models.AuditRun{}).
			Where("id = ?", auditID).
			Update("status", "running").Error; err != nil {
			t.Fatal(err)
		}

		req, _ := http.NewRequest("POST", "/api/v1/urls/"+testURL.ID.String()+"/audits", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusConflict {
			t.Fatalf("expected 409 for in-flight duplicate, got %d", w.Code)
		}
	})
}

// TestConcurrentTriggerExactlyOneAccepted fires many simultaneous trigger
// requests at a fresh URL. Exactly one must be accepted (202); every other
// outcome must be a clean 409 — never a 500 — thanks to the DB partial unique
// index + the application error mapping.
func TestConcurrentTriggerExactlyOneAccepted(t *testing.T) {
	router, db, _, cleanup := setupTestRouter(t)
	defer cleanup()

	u := models.URL{
		ID:                   uuid.New(),
		Label:                "Race",
		URL:                  "https://race.example.com",
		CheckIntervalMinutes: 1440,
		IsActive:             true,
	}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}

	const n = 8
	results := make(chan int, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req, _ := http.NewRequest("POST", "/api/v1/urls/"+u.ID.String()+"/audits", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			results <- w.Code
		}()
	}
	wg.Wait()
	close(results)

	accepted, conflicts, serverErrors := 0, 0, 0
	for code := range results {
		switch code {
		case http.StatusAccepted:
			accepted++
		case http.StatusConflict:
			conflicts++
		default:
			serverErrors++
		}
	}

	if accepted != 1 {
		t.Errorf("expected exactly 1 accepted trigger, got %d", accepted)
	}
	if serverErrors != 0 {
		t.Errorf("expected 0 server errors, got %d (codes: %+v)", serverErrors, results)
	}
	if accepted+conflicts != n {
		t.Errorf("expected %d-(accepted+conflicts)=0 others, got accepted=%d conflicts=%d", n, accepted, conflicts)
	}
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

func TestWorkerRecoversFromPanic(t *testing.T) {
	_, db, jobChan, cleanup := setupTestRouter(t)
	defer cleanup()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go handlers.StartAuditWorker(ctx, db, &panicPSIService{}, jobChan, 1)

	u := models.URL{
		ID:                   uuid.New(),
		Label:                "Panic",
		URL:                  "https://panic.example.com",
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

	jobChan <- handlers.AuditJob{AuditRunID: run.ID, URLID: u.ID, URL: u.URL}

	failed := waitForStatus(t, db, run.ID, "failed")
	if failed.ErrorMessage == nil || !strings.Contains(*failed.ErrorMessage, "crashed") {
		t.Errorf("expected failure message about worker crash, got %v", failed.ErrorMessage)
	}
}
