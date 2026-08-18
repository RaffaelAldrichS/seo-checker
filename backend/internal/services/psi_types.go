package services

// PSIResponse is the top-level structure for the PageSpeed Insights API response.
type PSIResponse struct {
	LighthouseResult *LighthouseResult `json:"lighthouseResult"`
}

// LighthouseResult contains the audit categories and individual audit results.
type LighthouseResult struct {
	Categories *Categories `json:"categories"`
	Audits     *Audits     `json:"audits"`
}

// Categories holds the scores for different Lighthouse categories.
type Categories struct {
	Performance   *CategoryScore `json:"performance"`
	Accessibility *CategoryScore `json:"accessibility"`
	BestPractices *CategoryScore `json:"best-practices"`
	SEO           *CategoryScore `json:"seo"`
}

// CategoryScore represents the score for a single Lighthouse category.
type CategoryScore struct {
	Score float64 `json:"score"`
}

// Audits contains the detailed results for individual metrics.
type Audits struct {
	LargestContentfulPaint *AuditResult `json:"largest-contentful-paint"`
	CumulativeLayoutShift  *AuditResult `json:"cumulative-layout-shift"`
	TotalBlockingTime      *AuditResult `json:"total-blocking-time"`
	InteractionToNextPaint *AuditResult `json:"interaction-to-next-paint"`
	ServerResponseTime     *AuditResult `json:"server-response-time"`
	FirstContentfulPaint   *AuditResult `json:"first-contentful-paint"`
}

// AuditResult holds the numeric value for a specific audit.
type AuditResult struct {
	NumericValue float64 `json:"numericValue"`
}
