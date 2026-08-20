package services

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestPSI_RunAudit(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(PSIResponse{
				LighthouseResult: &LighthouseResult{
					Categories: &Categories{
						Performance:   &CategoryScore{Score: 0.9},
						Accessibility: &CategoryScore{Score: 0.8},
						BestPractices: &CategoryScore{Score: 0.85},
						SEO:           &CategoryScore{Score: 0.95},
					},
					Audits: &Audits{
						LargestContentfulPaint: &AuditResult{NumericValue: 2000},
						CumulativeLayoutShift:  &AuditResult{NumericValue: 0.1},
						TotalBlockingTime:      &AuditResult{NumericValue: 150},
						InteractionToNextPaint: &AuditResult{NumericValue: 80},
						ServerResponseTime:     &AuditResult{NumericValue: 200},
						FirstContentfulPaint:   &AuditResult{NumericValue: 1200},
					},
				},
			})
		}))
		defer server.Close()

		svc := newPSIServiceWithTarget(t, server.URL)

		result, err := svc.RunAudit(context.Background(), "https://example.com", "desktop")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if result.PerformanceScore == nil || *result.PerformanceScore != 90 {
			t.Errorf("expected performance score 90, got %v", result.PerformanceScore)
		}
		if result.AccessibilityScore == nil || *result.AccessibilityScore != 80 {
			t.Errorf("expected accessibility score 80, got %v", result.AccessibilityScore)
		}
		if result.BestPracticesScore == nil || *result.BestPracticesScore != 85 {
			t.Errorf("expected best practices score 85, got %v", result.BestPracticesScore)
		}
		if result.SEOScore == nil || *result.SEOScore != 95 {
			t.Errorf("expected seo score 95, got %v", result.SEOScore)
		}
		if result.LCP == nil || *result.LCP != 2000 {
			t.Errorf("expected LCP 2000, got %v", result.LCP)
		}
		if result.CLS == nil || *result.CLS != 0.1 {
			t.Errorf("expected CLS 0.1, got %v", result.CLS)
		}
		if result.TBT == nil || *result.TBT != 150 {
			t.Errorf("expected TBT 150, got %v", result.TBT)
		}
		if result.INP == nil || *result.INP != 80 {
			t.Errorf("expected INP 80, got %v", result.INP)
		}
		if result.TTFB == nil || *result.TTFB != 200 {
			t.Errorf("expected TTFB 200, got %v", result.TTFB)
		}
		if result.FCP == nil || *result.FCP != 1200 {
			t.Errorf("expected FCP 1200, got %v", result.FCP)
		}
		if result.Status != "done" || result.Source != "api" {
			t.Errorf("expected status=done source=api, got status=%s source=%s", result.Status, result.Source)
		}
	})

	t.Run("rate limited", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusTooManyRequests)
		}))
		defer server.Close()

		svc := newPSIServiceWithTarget(t, server.URL)

		_, err := svc.RunAudit(context.Background(), "https://example.com", "mobile")
		if !errors.Is(err, ErrRateLimited) {
			t.Fatalf("expected ErrRateLimited, got %v", err)
		}
	})

	t.Run("non-200 status", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer server.Close()

		svc := newPSIServiceWithTarget(t, server.URL)

		_, err := svc.RunAudit(context.Background(), "https://example.com", "mobile")
		if err == nil {
			t.Fatal("expected error for 500 status")
		}
		if errors.Is(err, ErrRateLimited) {
			t.Fatalf("expected non-rate-limit error, got %v", err)
		}
	})

	t.Run("malformed json", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("{not valid json"))
		}))
		defer server.Close()

		svc := newPSIServiceWithTarget(t, server.URL)

		_, err := svc.RunAudit(context.Background(), "https://example.com", "mobile")
		if err == nil {
			t.Fatal("expected error for malformed json")
		}
	})

	t.Run("unexpected response shape", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(PSIResponse{LighthouseResult: nil})
		}))
		defer server.Close()

		svc := newPSIServiceWithTarget(t, server.URL)

		_, err := svc.RunAudit(context.Background(), "https://example.com", "mobile")
		if err == nil {
			t.Fatal("expected error for missing lighthouse result")
		}
	})

	t.Run("network timeout", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(2 * time.Second)
		}))
		defer server.Close()

		svc := newPSIServiceWithTarget(t, server.URL)

		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()

		_, err := svc.RunAudit(ctx, "https://example.com", "mobile")
		if err == nil {
			t.Fatal("expected timeout error")
		}
	})
}

func TestPSI_CheckAPI(t *testing.T) {
	t.Run("success 400", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
		}))
		defer server.Close()

		svc := newPSIServiceWithTarget(t, server.URL)
		err := svc.CheckAPI(context.Background())
		if err != nil {
			t.Fatalf("expected nil error on 400 response, got %v", err)
		}
	})

	t.Run("error 500", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer server.Close()

		svc := newPSIServiceWithTarget(t, server.URL)
		err := svc.CheckAPI(context.Background())
		if err == nil {
			t.Fatal("expected error on 500 response, got nil")
		}
	})

	t.Run("timeout", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(100 * time.Millisecond)
		}))
		defer server.Close()

		svc := newPSIServiceWithTarget(t, server.URL)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
		defer cancel()
		
		err := svc.CheckAPI(ctx)
		if err == nil {
			t.Fatal("expected timeout error")
		}
	})
}

// newPSIServiceWithTarget builds a PSI service whose HTTP client routes to the given mock server URL.
func newPSIServiceWithTarget(t *testing.T, targetURL string) PSIService {
	t.Helper()

	svc := NewPSIService("fake-key", nil)
	impl := svc.(*psiServiceImpl)

	oldTransport := impl.httpClient.Transport
	impl.httpClient.Transport = &mockTransport{targetURL: targetURL}
	t.Cleanup(func() { impl.httpClient.Transport = oldTransport })

	return svc
}

type mockTransport struct {
	targetURL string
}

func (m *mockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	mockURL, _ := url.Parse(m.targetURL)
	req.URL.Scheme = mockURL.Scheme
	req.URL.Host = mockURL.Host
	return http.DefaultTransport.RoundTrip(req)
}
