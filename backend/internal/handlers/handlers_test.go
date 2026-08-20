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
	"github.com/yourhandle/seo-checker/internal/repository"
	"gorm.io/datatypes"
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

func (m *mockPSIService) CheckAPI(ctx context.Context) error {
	return nil
}

// panicPSIService panics so we can verify the worker recovers and marks the
// run as failed instead of leaving it stuck in-flight forever.
type panicPSIService struct{}

func (m *panicPSIService) RunAudit(ctx context.Context, targetURL string, strategy string) (*models.AuditRun, error) {
	panic("mock psi panic")
}

func (m *panicPSIService) CheckAPI(ctx context.Context) error {
	return nil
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

	urlRepo := repository.NewURLRepository(db)
	auditRepo := repository.NewAuditRepository(db)

	urlHandler := handlers.NewURLHandler(urlRepo)
	auditHandler := handlers.NewAuditHandler(auditRepo, urlRepo, psiService, jobChan)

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

		var runs []models.AuditRun
		if err := json.Unmarshal(w.Body.Bytes(), &runs); err != nil {
			t.Fatal(err)
		}
		if len(runs) != 2 {
			t.Fatalf("expected 2 runs (mobile + desktop), got %d", len(runs))
		}
		if runs[0].Status != "pending" {
			t.Errorf("expected status 'pending', got '%s'", runs[0].Status)
		}
		auditID = runs[0].ID

		// Strategies are mobile + desktop, one job each
		strats := map[string]bool{}
		for i := 0; i < 2; i++ {
			select {
			case job := <-jobChan:
				if job.URLID != testURL.ID {
					t.Errorf("mismatch job payload")
				}
				if job.Strategy == "" {
					t.Error("job strategy must not be empty")
				}
				strats[job.Strategy] = true
			case <-time.After(1 * time.Second):
				t.Fatal("job not received in channel")
			}
		}
		if !strats["mobile"] || !strats["desktop"] {
			t.Errorf("expected both mobile and desktop jobs, got %v", strats)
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
		if len(runs) != 2 {
			t.Errorf("expected 2 runs, got %d", len(runs))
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
		if run.Strategy == "" {
			t.Error("audit detail must include strategy")
		}
	})

	// 4. Duplicate trigger while an audit is pending/running is rejected
	t.Run("Duplicate Trigger Rejected", func(t *testing.T) {
		// Force all in-flight runs into a running state so the dedup guard trips.
		if err := db.Model(&models.AuditRun{}).
			Where("url_id = ?", testURL.ID).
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

	urlRepo := repository.NewURLRepository(db)
	auditRepo := repository.NewAuditRepository(db)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go handlers.StartAuditWorker(ctx, auditRepo, urlRepo, &panicPSIService{}, jobChan, 1)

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

// TestDBErrorsDoNotLeakInternalDetails guards the "no raw driver error in
// response bodies" contract (see url_handler.go SendDBError, commit 883b69c).
// It opens a real connection, then closes the pool so every later query fails,
// and asserts the URL/audit endpoints reply with the generic DB_ERROR payload
// and never echo the underlying driver text. This is the anti-backslide
// regression for the audit_handler call sites that used to pass err.Error()
// straight to the client. Like the other handler tests it needs a live
// TEST_DATABASE_URL. (A GORM postgres Dialector pings eagerly during Open, so
// a dead DSN cannot be used to construct the failing handle.)
func TestDBErrorsDoNotLeakInternalDetails(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set — skipping integration test")
	}

	db, cleanup, err := database.Connect(dsn)
	if err != nil {
		t.Skipf("postgres unavailable (%v) — skipping integration test", err)
	}
	defer cleanup()

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	// Close the pool now that GORM has finished initializing. Every subsequent
	// query fails with "sql: database is closed".
	if err := sqlDB.Close(); err != nil {
		t.Fatal(err)
	}

	gin.SetMode(gin.TestMode)
	router := gin.Default()
	urlRepo := repository.NewURLRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	urlHandler := handlers.NewURLHandler(urlRepo)
	auditHandler := handlers.NewAuditHandler(auditRepo, urlRepo, &mockPSIService{}, make(chan handlers.AuditJob))
	router.POST("/api/v1/urls", urlHandler.Create)
	router.GET("/api/v1/urls", urlHandler.List)
	router.POST("/api/v1/urls/:id/audits", auditHandler.TriggerAudit)
	router.GET("/api/v1/urls/:id/audits", auditHandler.GetAuditHistory)
	router.GET("/api/v1/audits/:id", auditHandler.GetAuditDetail)

	unknown := uuid.NewString()
	tests := []struct {
		name   string
		method string
		path   string
	}{
		{"URL create", "POST", "/api/v1/urls"},
		{"URL list", "GET", "/api/v1/urls"},
		{"Trigger audit", "POST", "/api/v1/urls/" + unknown + "/audits"},
		{"Audit history", "GET", "/api/v1/urls/" + unknown + "/audits"},
		{"Audit detail", "GET", "/api/v1/audits/" + unknown},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			body := bytes.NewBufferString(`{"label":"x","url":"https://example.com","check_interval_minutes":60}`)
			req, _ := http.NewRequest(tc.method, tc.path, body)
			if tc.method == http.MethodPost && tc.path == "/api/v1/urls" {
				req.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != http.StatusInternalServerError {
				t.Fatalf("expected 500, got %d (body %s)", w.Code, w.Body.String())
			}
			respBody := w.Body.String()
			if strings.Contains(respBody, "closed") || strings.Contains(respBody, "connection") {
				t.Errorf("response leaked driver internals: %s", respBody)
			}
			var resp handlers.ErrorResponse
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("expected ErrorResponse JSON, got %v (body %s)", err, respBody)
			}
			if resp.Code != "DB_ERROR" || resp.Error == "" {
				t.Errorf("expected generic DB_ERROR payload, got %+v", resp)
			}
		})
	}
}

// TestAuditDetailLightSkipsRawJSON pins the "light" read used by frontend
// polling: it must return the same run without the multi-MB raw_json payload.
// The full detail (with raw_json) stays the default so opening a page still
// fetches everything once.
func TestAuditDetailLightSkipsRawJSON(t *testing.T) {
	router, db, _, cleanup := setupTestRouter(t)
	defer cleanup()

	u := models.URL{
		ID:                   uuid.New(),
		Label:                "Light",
		URL:                  "https://light.example.com",
		CheckIntervalMinutes: 1440,
		IsActive:             true,
	}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	raw := datatypes.JSON([]byte(`{"lighthouse":{"score":0.9}}`))
	run := models.AuditRun{
		ID:          uuid.New(),
		URLID:       u.ID,
		TriggeredAt: now,
		Status:      "done",
		Source:      "api",
		RawJSON:     raw,
	}
	if err := db.Create(&run).Error; err != nil {
		t.Fatal(err)
	}

	get := func(path string) models.AuditRun {
		req, _ := http.NewRequest("GET", "/api/v1/audits/"+run.ID.String()+path, nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("GET %s: expected 200, got %d (body %s)", path, w.Code, w.Body.String())
		}
		var got models.AuditRun
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatalf("GET %s: decode: %v", path, err)
		}
		return got
	}

	t.Run("default returns raw_json", func(t *testing.T) {
		got := get("")
		if got.ID != run.ID {
			t.Errorf("expected run %s, got %s", run.ID, got.ID)
		}
		if len(got.RawJSON) == 0 {
			t.Error("expected raw_json on the default detail read")
		}
	})

	t.Run("light=1 omits raw_json", func(t *testing.T) {
		got := get("?light=1")
		if got.ID != run.ID {
			t.Errorf("expected run %s, got %s", run.ID, got.ID)
		}
		if len(got.RawJSON) != 0 {
			t.Error("light read must not return raw_json")
		}
	})
}

// TestGetAuditHistoryPagination exercises every interesting corner of the
// history pagination parse: missing/zero/negative/non-numeric/gigantic limit,
// negative offset, and offset past the data set — not just the giant-limit
// example from the audit. Effective values must be echoed in X-Pagination-*
// headers, and a clamped limit must be visible to the caller (never silent).
func TestGetAuditHistoryPagination(t *testing.T) {
	router, db, _, cleanup := setupTestRouter(t)
	defer cleanup()

	u := models.URL{
		ID:                   uuid.New(),
		Label:                "Pages",
		URL:                  "https://pages.example.com",
		CheckIntervalMinutes: 1440,
		IsActive:             true,
	}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}

	// 5 done runs spread over time; index 4 is the newest.
	now := time.Now()
	var latestID uuid.UUID
	for i := 0; i < 5; i++ {
		score := float64(70 + i)
		run := models.AuditRun{
			ID:               uuid.New(),
			URLID:            u.ID,
			TriggeredAt:      now.Add(time.Duration(i) * time.Minute),
			PerformanceScore: &score,
			Source:           "api",
			Status:           "done",
		}
		if i == 4 {
			latestID = run.ID
		}
		if err := db.Create(&run).Error; err != nil {
			t.Fatal(err)
		}
	}

	get := func(path string) (*httptest.ResponseRecorder, []models.AuditRun) {
		req, _ := http.NewRequest("GET", "/api/v1/urls/"+u.ID.String()+"/audits"+path, nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("GET %s: expected 200, got %d (body %s)", path, w.Code, w.Body.String())
		}
		var runs []models.AuditRun
		if err := json.Unmarshal(w.Body.Bytes(), &runs); err != nil {
			t.Fatalf("GET %s: decode: %v (body %s)", path, err, w.Body.String())
		}
		return w, runs
	}

	t.Run("no params -> default limit 50", func(t *testing.T) {
		w, runs := get("")
		if len(runs) != 5 {
			t.Errorf("expected 5 runs, got %d", len(runs))
		}
		if got := w.Header().Get("X-Pagination-Limit"); got != "50" {
			t.Errorf("expected limit header 50, got %q", got)
		}
		if got := w.Header().Get("X-Pagination-Offset"); got != "0" {
			t.Errorf("expected offset header 0, got %q", got)
		}
		if got := w.Header().Get("X-Pagination-Count"); got != "5" {
			t.Errorf("expected count header 5, got %q", got)
		}
	})

	t.Run("limit honored + newest first", func(t *testing.T) {
		_, runs := get("?limit=3")
		if len(runs) != 3 {
			t.Fatalf("expected 3 runs, got %d", len(runs))
		}
		if runs[0].ID != latestID {
			t.Errorf("expected newest run first, got %s", runs[0].ID)
		}
	})

	t.Run("limit=0 falls back to default", func(t *testing.T) {
		w, runs := get("?limit=0")
		if len(runs) != 5 {
			t.Errorf("expected 5 runs, got %d", len(runs))
		}
		if got := w.Header().Get("X-Pagination-Limit"); got != "50" {
			t.Errorf("expected limit header 50, got %q", got)
		}
	})

	t.Run("negative limit falls back to default", func(t *testing.T) {
		w, runs := get("?limit=-7")
		if len(runs) != 5 {
			t.Errorf("expected 5 runs, got %d", len(runs))
		}
		if got := w.Header().Get("X-Pagination-Limit"); got != "50" {
			t.Errorf("expected limit header 50, got %q", got)
		}
	})

	t.Run("non-numeric limit falls back to default", func(t *testing.T) {
		w, runs := get("?limit=abc")
		if len(runs) != 5 {
			t.Errorf("expected 5 runs, got %d", len(runs))
		}
		if got := w.Header().Get("X-Pagination-Limit"); got != "50" {
			t.Errorf("expected limit header 50, got %q", got)
		}
	})

	t.Run("oversized limit clamped to 100 (visible in header)", func(t *testing.T) {
		w, runs := get("?limit=999999999")
		if len(runs) != 5 {
			t.Errorf("expected 5 runs, got %d", len(runs))
		}
		if got := w.Header().Get("X-Pagination-Limit"); got != "100" {
			t.Errorf("expected clamped limit header 100, got %q", got)
		}
	})

	t.Run("negative offset falls back to 0", func(t *testing.T) {
		w, runs := get("?offset=-1")
		if len(runs) != 5 {
			t.Errorf("expected 5 runs, got %d", len(runs))
		}
		if got := w.Header().Get("X-Pagination-Offset"); got != "0" {
			t.Errorf("expected offset header 0, got %q", got)
		}
	})

	t.Run("offset + limit combination", func(t *testing.T) {
		w, runs := get("?offset=3&limit=2")
		if len(runs) != 2 {
			t.Fatalf("expected 2 runs, got %d", len(runs))
		}
		if got := w.Header().Get("X-Pagination-Limit"); got != "2" {
			t.Errorf("expected limit header 2, got %q", got)
		}
		if got := w.Header().Get("X-Pagination-Offset"); got != "3" {
			t.Errorf("expected offset header 3, got %q", got)
		}
		if runs[0].ID == latestID {
			t.Errorf("offset=3 must skip the newest runs, latest returned first: %s", runs[0].ID)
		}
	})

	t.Run("offset past data set returns empty", func(t *testing.T) {
		w, runs := get("?offset=99")
		if len(runs) != 0 {
			t.Errorf("expected 0 runs, got %d", len(runs))
		}
		if got := w.Header().Get("X-Pagination-Count"); got != "0" {
			t.Errorf("expected count header 0, got %q", got)
		}
	})
}
