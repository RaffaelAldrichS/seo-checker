package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/handlers"
	"github.com/gin-gonic/gin"
)

func setupRateLimitRouter(limit int, windowSec int) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(handlers.RateLimit(limit, windowSec))
	r.GET("/ping", func(c *gin.Context) { c.String(http.StatusOK, "pong") })
	return r
}

func TestRateLimit(t *testing.T) {
	r := setupRateLimitRouter(2, 60)

	do := func() int {
		req := httptest.NewRequest("GET", "/ping", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}

	if code := do(); code != http.StatusOK {
		t.Errorf("first request: expected 200, got %d", code)
	}
	if code := do(); code != http.StatusOK {
		t.Errorf("second request: expected 200, got %d", code)
	}
	if code := do(); code != http.StatusTooManyRequests {
		t.Errorf("third request: expected 429, got %d", code)
	}
}

func TestRateLimitSeparateClients(t *testing.T) {
	r := setupRateLimitRouter(1, 60)

	req1 := httptest.NewRequest("GET", "/ping", nil)
	req1.RemoteAddr = "10.0.0.1:1234"
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	req2 := httptest.NewRequest("GET", "/ping", nil)
	req2.RemoteAddr = "10.0.0.2:5678"
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	if w1.Code != http.StatusOK || w2.Code != http.StatusOK {
		t.Errorf("different clients must be limited independently: got %d and %d", w1.Code, w2.Code)
	}
}

func TestRateLimitUnlimitedWhenZero(t *testing.T) {
	r := setupRateLimitRouter(0, 60)

	for i := 0; i < 5; i++ {
		req := httptest.NewRequest("GET", "/ping", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 when rate limit disabled, got %d", w.Code)
		}
	}
}
