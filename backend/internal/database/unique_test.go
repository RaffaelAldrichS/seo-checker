package database_test

import (
	"errors"
	"testing"

	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/database"
	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestIsUniqueViolation(t *testing.T) {
	pgErr := &pgconn.PgError{Code: "23505", Message: "duplicate key value violates unique constraint"}
	if !database.IsUniqueViolation(pgErr) {
		t.Error("expected PgError 23505 to be a unique violation")
	}

	other := &pgconn.PgError{Code: "08006", Message: "conn"}
	if database.IsUniqueViolation(other) {
		t.Error("expected non-23505 PgError not to be a unique violation")
	}

	if database.IsUniqueViolation(errors.New("generic")) {
		t.Error("expected non-PgError not to be a unique violation")
	}
}

func TestDuplicateInflightInsertRejectedByConstraint(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	if err := database.Migrate(db); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	u := models.URL{
		ID:                   uuid.New(),
		Label:                "Dup",
		URL:                  "https://dup.example.com",
		CheckIntervalMinutes: 1440,
		IsActive:             true,
	}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}

	mkRun := func(id uuid.UUID) *models.AuditRun {
		return &models.AuditRun{ID: id, URLID: u.ID, Status: "pending", Source: "api"}
	}

	if err := db.Create(mkRun(uuid.New())).Error; err != nil {
		t.Fatalf("first inflight insert should succeed: %v", err)
	}
	if err := db.Create(mkRun(uuid.New())).Error; err == nil {
		t.Fatal("second inflight insert for same URL should be rejected by unique index")
	}
	if !database.IsUniqueViolation(db.Create(mkRun(uuid.New())).Error) {
		t.Error("expected unique violation error from duplicate inflight insert")
	}

	// A done run is not in-flight, so it must not collide with the constraint.
	if err := db.Create(&models.AuditRun{ID: uuid.New(), URLID: u.ID, Status: "done", Source: "api"}).Error; err != nil {
		t.Fatalf("done run should be allowed next to an inflight one: %v", err)
	}
}
