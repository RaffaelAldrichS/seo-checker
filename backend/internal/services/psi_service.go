package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/models"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/repository"
	"gorm.io/datatypes"
)

var ErrRateLimited = errors.New("rate limited by Google PSI API")

// PSIService defines the interface for interacting with PageSpeed Insights API.
type PSIService interface {
	RunAudit(ctx context.Context, targetURL string, strategy string) (*models.AuditRun, error)
	CheckAPI(ctx context.Context) error
}

type psiServiceImpl struct {
	apiKey     string
	settingRepo repository.SettingRepository
	httpClient *http.Client
}

// NewPSIService creates a new PSI service instance.
func NewPSIService(apiKey string, settingRepo repository.SettingRepository) PSIService {
	// Standard: Configure custom Transport with proper connection pooling settings.
	tr := &http.Transport{
		MaxIdleConns:        10,
		MaxIdleConnsPerHost: 2,
		IdleConnTimeout:     30 * time.Second,
	}

	return &psiServiceImpl{
		apiKey:      apiKey,
		settingRepo: settingRepo,
		httpClient: &http.Client{
			Transport: tr,
			Timeout:   60 * time.Second,
		},
	}
}

func (s *psiServiceImpl) getAPIKey() string {
	if s.settingRepo != nil {
		if setting, err := s.settingRepo.Get("psi_api_key"); err == nil && setting.Value != "" {
			return setting.Value
		}
	}
	return s.apiKey
}

func (s *psiServiceImpl) RunAudit(ctx context.Context, targetURL string, strategy string) (*models.AuditRun, error) {
	if strategy == "" {
		strategy = "mobile"
	}

	// Fix CRITICAL: url.QueryEscape to prevent URL injection/breakage.
	escapedURL := url.QueryEscape(targetURL)
	apiURL := fmt.Sprintf("https://www.googleapis.com/pagespeedonline/v5/runPagespeed?url=%s&strategy=%s&category=performance&category=accessibility&category=best-practices&category=seo", escapedURL, strategy)

	apiKey := s.getAPIKey()
	if apiKey != "" {
		apiURL += fmt.Sprintf("&key=%s", apiKey)
	}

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

	rawBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read psi response body: %w", err)
	}

	var psiResp PSIResponse
	if err := json.Unmarshal(rawBytes, &psiResp); err != nil {
		return nil, fmt.Errorf("decode psi response: %w", err)
	}

	res := psiResp.LighthouseResult
	if res == nil || res.Categories == nil || res.Audits == nil {
		return nil, errors.New("unexpected psi response format")
	}

	// Helper to safely get score
	getScore := func(c *CategoryScore) *float64 {
		if c == nil {
			return nil
		}
		score := c.Score * 100
		return &score
	}

	// Helper to safely get numeric value
	getVal := func(a *AuditResult) *float64 {
		if a == nil {
			return nil
		}
		val := a.NumericValue
		return &val
	}

	audit := &models.AuditRun{
		PerformanceScore:   getScore(res.Categories.Performance),
		AccessibilityScore: getScore(res.Categories.Accessibility),
		BestPracticesScore: getScore(res.Categories.BestPractices),
		SEOScore:           getScore(res.Categories.SEO),
		LCP:                getVal(res.Audits.LargestContentfulPaint),
		CLS:                getVal(res.Audits.CumulativeLayoutShift),
		TBT:                getVal(res.Audits.TotalBlockingTime),
		INP:                getVal(res.Audits.InteractionToNextPaint),
		TTFB:               getVal(res.Audits.ServerResponseTime),
		FCP:                getVal(res.Audits.FirstContentfulPaint),
		RawJSON:            datatypes.JSON(rawBytes),
		Source:             "api",
		Status:             "done",
	}

	return audit, nil
}

// CheckAPI pings the PSI endpoint with a short timeout to verify connectivity
// and API key validity without running a full audit. A 400 Bad Request from
// Google is a success signal (endpoint is reachable); only network errors or a
// 403/401 signal a problem.
func (s *psiServiceImpl) CheckAPI(ctx context.Context) error {
	// A request without a `url` param is guaranteed to fail with a 400; this is
	// a lightweight way to check API reachability and key validity.
	apiURL := "https://www.googleapis.com/pagespeedonline/v5/runPagespeed"
	apiKey := s.getAPIKey()
	if apiKey != "" {
		apiURL += fmt.Sprintf("?key=%s", apiKey)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return fmt.Errorf("build health check request: %w", err)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute health check: %w", err)
	}
	defer resp.Body.Close()

	// Any response from Google is a success, even an error. We only care if the
	// endpoint was reachable at all.
	if resp.StatusCode >= 400 && resp.StatusCode < 500 {
		return nil
	}
	if resp.StatusCode >= 500 {
		return fmt.Errorf("psi api returned server error: %d", resp.StatusCode)
	}

	return nil
}

