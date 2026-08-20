package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/handlers"
	"github.com/gin-gonic/gin"
)

func setupMiddlewareRouter(origins string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(handlers.CORSMiddleware(origins))
	r.GET("/ping", func(c *gin.Context) { c.String(http.StatusOK, "pong") })
	return r
}

func TestCORSWildcardAllowsAnyOrigin(t *testing.T) {
	r := setupMiddlewareRouter("*")
	req := httptest.NewRequest("GET", "/ping", nil)
	req.Header.Set("Origin", "https://evil.example.com")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "https://evil.example.com" {
		t.Errorf("expected echoed origin, got %q", got)
	}
	// Wildcard mode must NOT grant credentials, else any origin can send cookies.
	if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "" {
		t.Errorf("expected no Allow-Credentials in wildcard mode, got %q", got)
	}
}

func TestCORSExplicitListAllowsOnlyListedOrigin(t *testing.T) {
	r := setupMiddlewareRouter("http://localhost:5173,https://app.example.com")

	t.Run("allowed origin echoed", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/ping", nil)
		req.Header.Set("Origin", "https://app.example.com")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "https://app.example.com" {
			t.Errorf("expected allowed origin echoed, got %q", got)
		}
		if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
			t.Errorf("expected Allow-Credentials true for explicit origin, got %q", got)
		}
	})

	t.Run("unlisted origin denied", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/ping", nil)
		req.Header.Set("Origin", "https://evil.example.com")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("expected no Allow-Origin for unlisted origin, got %q", got)
		}
		if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "" {
			t.Errorf("expected no Allow-Credentials for unlisted origin, got %q", got)
		}
	})
}

func TestCORSPreflightReturns204(t *testing.T) {
	r := setupMiddlewareRouter("*")
	req := httptest.NewRequest("OPTIONS", "/ping", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "POST")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected 204 for preflight, got %d", w.Code)
	}
	if got := w.Header().Get("Access-Control-Allow-Methods"); got == "" {
		t.Error("expected Allow-Methods header on preflight")
	}
}

func setupAuthRouter(token string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(handlers.AuthRequired(token))
	r.GET("/protected", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	return r
}

func TestAuthRequired(t *testing.T) {
	t.Run("no token configured allows all", func(t *testing.T) {
		r := setupAuthRouter("")
		req := httptest.NewRequest("GET", "/protected", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("expected 200 when auth disabled, got %d", w.Code)
		}
	})

	t.Run("missing header rejected", func(t *testing.T) {
		r := setupAuthRouter("sekret")
		req := httptest.NewRequest("GET", "/protected", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("expected 401 without token, got %d", w.Code)
		}
	})

	t.Run("wrong token rejected", func(t *testing.T) {
		r := setupAuthRouter("sekret")
		req := httptest.NewRequest("GET", "/protected", nil)
		req.Header.Set("Authorization", "Bearer wrong")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("expected 401 with wrong token, got %d", w.Code)
		}
	})

	t.Run("correct token allowed", func(t *testing.T) {
		r := setupAuthRouter("sekret")
		req := httptest.NewRequest("GET", "/protected", nil)
		req.Header.Set("Authorization", "Bearer sekret")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("expected 200 with correct token, got %d", w.Code)
		}
	})

	t.Run("malformed scheme rejected", func(t *testing.T) {
		r := setupAuthRouter("sekret")
		req := httptest.NewRequest("GET", "/protected", nil)
		req.Header.Set("Authorization", "sekret")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("expected 401 with malformed scheme, got %d", w.Code)
		}
	})
}
