package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/yourhandle/seo-checker/internal/models"
)

var ErrRateLimited = errors.New("rate limited by Google PSI API")

// PSIService defines the interface for interacting with PageSpeed Insights API.
type PSIService interface {
	RunAudit(ctx context.Context, targetURL string, strategy string) (*models.AuditRun, error)
}

type psiServiceImpl struct {
	apiKey     string
	httpClient *http.Client
}

// NewPSIService creates a new PSI service instance.
func NewPSIService(apiKey string) PSIService {
	// Standard: Configure custom Transport with proper connection pooling settings.
	tr := &http.Transport{
		MaxIdleConns:        10,
		MaxIdleConnsPerHost: 2,
		IdleConnTimeout:     30 * time.Second,
	}

	return &psiServiceImpl{
		apiKey: apiKey,
		httpClient: &http.Client{
			Transport: tr,
			Timeout:   60 * time.Second,
		},
	}
}

func (s *psiServiceImpl) RunAudit(ctx context.Context, targetURL string, strategy string) (*models.AuditRun, error) {
	if strategy == "" {
		strategy = "mobile"
	}

	// Fix CRITICAL: url.QueryEscape to prevent URL injection/breakage.
	escapedURL := url.QueryEscape(targetURL)
	apiURL := fmt.Sprintf("https://www.googleapis.com/pagespeedonline/v5/runPagespeed?url=%s&strategy=%s&category=performance&category=accessibility&category=best-practices&category=seo&key=%s", escapedURL, strategy, s.apiKey)

	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build psi request: %w", err)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute psi api call: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, ErrRateLimited
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("psi api returned status: %d", resp.StatusCode)
	}

	var psiResp PSIResponse
	if err := json.NewDecoder(resp.Body).Decode(&psiResp); err != nil {
		return nil, fmt.Errorf("decode psi response: %w", err)
	}

	res := psiResp.LighthouseResult
	if res == nil || res.Categories == nil || res.Audits == nil {
		return nil, errors.New("unexpected psi response format")
	}

	// Helper to safely get score
	getScore := func(c *CategoryScore) float64 {
		if c == nil {
			return 0
		}
		return c.Score * 100
	}

	// Helper to safely get numeric value
	getVal := func(a *AuditResult) float64 {
		if a == nil {
			return 0
		}
		return a.NumericValue
	}

	audit := &models.AuditRun{
		PerformanceScore:   ptr(getScore(res.Categories.Performance)),
		AccessibilityScore: ptr(getScore(res.Categories.Accessibility)),
		BestPracticesScore: ptr(getScore(res.Categories.BestPractices)),
		SEOScore:           ptr(getScore(res.Categories.SEO)),
		LCP:                ptr(getVal(res.Audits.LargestContentfulPaint)),
		CLS:                ptr(getVal(res.Audits.CumulativeLayoutShift)),
		TBT:                ptr(getVal(res.Audits.TotalBlockingTime)),
		INP:                ptr(getVal(res.Audits.InteractionToNextPaint)),
		TTFB:               ptr(getVal(res.Audits.ServerResponseTime)),
		FCP:                ptr(getVal(res.Audits.FirstContentfulPaint)),
		Source:             "api",
		Status:             "done",
	}

	return audit, nil
}

func ptr(f float64) *float64 {
	return &f
}
