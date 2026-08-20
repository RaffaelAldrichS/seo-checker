package database

import (
	"time"

	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Seed inserts 1 sample URL and 10 sample AuditRuns for development.
func Seed(db *gorm.DB) error {
	var count int64
	db.Model(&models.URL{}).Count(&count)
	if count > 0 {
		return nil // already seeded
	}

	sampleURL := models.URL{
		ID:                   uuid.New(),
		Label:                "Example Domain",
		URL:                  "https://example.com",
		CheckIntervalMinutes: 1440,
		IsActive:             true,
	}
	if err := db.Create(&sampleURL).Error; err != nil {
		return err
	}

	now := time.Now()
	for i := 0; i < 10; i++ {
		for _, strategy := range []string{"mobile", "desktop"} {
			perf := float64(70 + i)
			if strategy == "desktop" {
				perf = float64(80 + i) // desktop usually slightly faster/better
			}
			acc := float64(85 + i)
			bp := float64(80 + i)
			seo := float64(90 + i)
			lcp := float64(2500 - i*100)
			cls := 0.1
			tbt := float64(300 - i*20)
			inp := float64(200 - i*10)
			ttfb := float64(600 - i*30)
			fcp := float64(1800 - i*80)

			run := models.AuditRun{
				ID:                 uuid.New(),
				URLID:              sampleURL.ID,
				TriggeredAt:        now.Add(-time.Duration(10-i) * 24 * time.Hour),
				PerformanceScore:   &perf,
				AccessibilityScore: &acc,
				BestPracticesScore: &bp,
				SEOScore:           &seo,
				LCP:                &lcp,
				CLS:                &cls,
				TBT:                &tbt,
				INP:                &inp,
				TTFB:               &ttfb,
				FCP:                &fcp,
				Strategy:           strategy,
				Source:             "api",
				Status:             "done",
			}
			if err := db.Create(&run).Error; err != nil {
				return err
			}
		}
	}
	return nil
}
