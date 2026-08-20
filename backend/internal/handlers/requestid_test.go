package handlers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/handlers"
	"github.com/gin-gonic/gin"
)

func setupRequestIDRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(handlers.RequestIDMiddleware())
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"request_id": handlers.RequestIDFrom(c)})
	})
	return r
}

func TestRequestIDGeneratedWhenAbsent(t *testing.T) {
	r := setupRequestIDRouter()
	req := httptest.NewRequest("GET", "/ping", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	id := w.Header().Get("X-Request-ID")
	if id == "" {
		t.Fatal("expected generated X-Request-ID in response header")
	}
}

func TestRequestIDEchoedWhenProvided(t *testing.T) {
	r := setupRequestIDRouter()
	req := httptest.NewRequest("GET", "/ping", nil)
	req.Header.Set("X-Request-ID", "trace-123")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if got := w.Header().Get("X-Request-ID"); got != "trace-123" {
		t.Errorf("X-Request-ID = %q, want trace-123", got)
	}
}

func TestRequestIDInContext(t *testing.T) {
	r := setupRequestIDRouter()
	req := httptest.NewRequest("GET", "/ping", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["request_id"] == "" {
		t.Error("expected request_id in response body")
	}
	if body["request_id"] != w.Header().Get("X-Request-ID") {
		t.Errorf("body request_id %q != header X-Request-ID %q", body["request_id"], w.Header().Get("X-Request-ID"))
	}
}
