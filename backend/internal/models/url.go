package models

import (
	"time"

	"github.com/google/uuid"
)

// URL represents a website URL that needs to be monitored.
type URL struct {
	ID                   uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	Label                string     `gorm:"size:100;not null" json:"label"`
	URL                  string     `gorm:"not null;uniqueIndex" json:"url"`
	CheckIntervalMinutes int        `gorm:"default:1440;not null" json:"check_interval_minutes"`
	IsActive             bool       `gorm:"default:true;not null" json:"is_active"`
	LastAuditAt          *time.Time `json:"last_audit_at"` // Added LastAuditAt (identified during review)
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`

	AuditRuns []AuditRun `gorm:"foreignKey:URLID;constraint:OnDelete:CASCADE" json:"audit_runs,omitempty"`
}
