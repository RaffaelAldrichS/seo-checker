package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// AuditRun represents a single Lighthouse audit execution for a specific URL.
type AuditRun struct {
	ID                 uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	URLID              uuid.UUID      `gorm:"type:uuid;not null;index:idx_audit_runs_url_triggered,priority:1" json:"url_id"`
	TriggeredAt        time.Time      `gorm:"not null;index:idx_audit_runs_url_triggered,priority:2" json:"triggered_at"`
	PerformanceScore   *float64       `json:"performance_score"`
	AccessibilityScore *float64       `json:"accessibility_score"`
	BestPracticesScore *float64       `json:"best_practices_score"`
	SEOScore           *float64       `json:"seo_score"`
	LCP                *float64       `json:"lcp"`  // ms
	CLS                *float64       `json:"cls"`  // unitless
	TBT                *float64       `json:"tbt"`  // ms
	INP                *float64       `json:"inp"`  // ms
	TTFB               *float64       `json:"ttfb"` // ms
	FCP                *float64       `json:"fcp"`  // ms
	RawJSON            datatypes.JSON `gorm:"type:jsonb" json:"raw_json,omitempty"`
	Strategy           string         `gorm:"size:20;not null;default:'mobile'" json:"strategy"` // "mobile" | "desktop"
	Source             string         `gorm:"size:20;not null;default:'api'" json:"source"`      // "api" | "manual"
	Status             string         `gorm:"size:20;not null;default:'pending'" json:"status"`  // "pending" | "running" | "done" | "failed"
	ErrorMessage       *string        `json:"error_message"`
	CreatedAt          time.Time      `json:"created_at"`

	URL *URL `gorm:"foreignKey:URLID" json:"url,omitempty"`
}
