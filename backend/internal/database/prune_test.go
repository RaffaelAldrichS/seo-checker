package database_test

import (
	"testing"
	"time"

	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/database"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/models"
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

func TestPruneOldRawJSON(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	if err := database.Migrate(db); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	u := models.URL{
		ID:                   uuid.New(),
		Label:                "Prune",
		URL:                  "https://prune.example.com",
		CheckIntervalMinutes: 1440,
		IsActive:             true,
	}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	old := models.AuditRun{
		ID:          uuid.New(),
		URLID:       u.ID,
		TriggeredAt: now.Add(-40 * 24 * time.Hour),
		Status:      "done",
		RawJSON:     datatypes.JSON(`{"lhr": true}`),
	}
	fresh := models.AuditRun{
		ID:          uuid.New(),
		URLID:       u.ID,
		TriggeredAt: now.Add(-1 * 24 * time.Hour),
		Status:      "done",
		RawJSON:     datatypes.JSON(`{"lhr": true}`),
	}
	noRaw := models.AuditRun{
		ID:          uuid.New(),
		URLID:       u.ID,
		TriggeredAt: now.Add(-50 * 24 * time.Hour),
		Status:      "done",
	}
	for _, r := range []models.AuditRun{old, fresh, noRaw} {
		if err := db.Create(&r).Error; err != nil {
			t.Fatal(err)
		}
	}

	cutoff := now.Add(-30 * 24 * time.Hour)
	n, err := database.PruneOldRawJSON(db, cutoff)
	if err != nil {
		t.Fatalf("PruneOldRawJSON: %v", err)
	}
	if n != 1 {
		t.Errorf("expected 1 row pruned, got %d", n)
	}

	var oldAfter models.AuditRun
	if err := db.First(&oldAfter, "id = ?", old.ID).Error; err != nil {
		t.Fatal(err)
	}
	if len(oldAfter.RawJSON) != 0 {
		t.Errorf("expected old run raw_json to be NULL, got %q", oldAfter.RawJSON)
	}

	var freshAfter models.AuditRun
	if err := db.First(&freshAfter, "id = ?", fresh.ID).Error; err != nil {
		t.Fatal(err)
	}
	if len(freshAfter.RawJSON) == 0 {
		t.Error("fresh run raw_json must be preserved")
	}
}
