package handlers_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/handlers"
	"github.com/gin-gonic/gin"
)

func setupSendDBErrorRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/boom", func(c *gin.Context) {
		handlers.SendDBError(c, errors.New("pq: relation \"secret_table\" does not exist"))
	})
	return r
}

func TestSendDBError(t *testing.T) {
	r := setupSendDBErrorRouter()
	req := httptest.NewRequest("GET", "/boom", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}

	body := w.Body.String()

	// The internal error detail must not reach the client.
	for _, leak := range []string{"secret_table", "pq:", "relation"} {
		if strings.Contains(body, leak) {
			t.Errorf("response leaks internal detail %q: %s", leak, body)
		}
	}

	if !strings.Contains(body, `"code":"DB_ERROR"`) {
		t.Errorf("expected DB_ERROR code in response, got: %s", body)
	}
	if !strings.Contains(body, "Internal server error") {
		t.Errorf("expected generic message in response, got: %s", body)
	}
}

func TestSendErrorPassthrough(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/custom", func(c *gin.Context) {
		handlers.SendError(c, http.StatusBadRequest, "custom message", "CUSTOM")
	})

	req := httptest.NewRequest("GET", "/custom", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, "custom message") || !strings.Contains(body, `"code":"CUSTOM"`) {
		t.Errorf("SendError response unexpected: %s", body)
	}
}
