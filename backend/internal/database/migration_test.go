package database_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/database"
	"gorm.io/gorm"
)

// isolatedDB connects to TEST_DATABASE_URL's server, creates a throwaway
// database, and returns a gorm handle to it plus a cleanup that drops it.
func isolatedDB(t *testing.T) (*gorm.DB, func()) {
	t.Helper()
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL not set — skipping integration test")
	}

	admin, cleanup, err := database.Connect(base)
	if err != nil {
		t.Skipf("postgres unavailable (%v) — skipping integration test", err)
	}
	defer cleanup()

	name := fmt.Sprintf("seo_ck_migrate_%d", time.Now().UnixNano())
	if err := admin.Exec("CREATE DATABASE \"" + name + "\"").Error; err != nil {
		t.Fatalf("create throwaway db: %v", err)
	}

	dsn := regexp.MustCompile(`dbname=\S+`).ReplaceAllString(base, "dbname="+name)
	db, cleanupDB, err := database.Connect(dsn)
	if err != nil {
		t.Fatalf("connect throwaway db: %v", err)
	}

	teardown := func() {
		cleanupDB()
		admin.Exec("DROP DATABASE \"" + name + "\" WITH (FORCE)")
	}
	return db, teardown
}

func schemaVersion(t *testing.T, db *gorm.DB) (int64, bool) {
	t.Helper()
	var version int64
	var dirty bool
	if err := db.Raw("SELECT version, dirty FROM schema_migrations").Row().Scan(&version, &dirty); err != nil {
		t.Fatalf("read schema_migrations: %v", err)
	}
	return version, dirty
}

func TestMigrateAppliesAllMigrations(t *testing.T) {
	db, teardown := isolatedDB(t)
	defer teardown()

	if err := database.Migrate(db); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	v, dirty := schemaVersion(t, db)
	if v != 3 {
		t.Errorf("migration version = %d, want 3", v)
	}
	if dirty {
		t.Error("migrations should not be dirty")
	}
	if !db.Migrator().HasTable("urls") || !db.Migrator().HasTable("audit_runs") {
		t.Error("expected urls and audit_runs tables to exist")
	}
	if !db.Migrator().HasIndex("audit_runs", "uq_audit_runs_inflight") {
		t.Error("expected uq_audit_runs_inflight partial unique index")
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	db, teardown := isolatedDB(t)
	defer teardown()

	if err := database.Migrate(db); err != nil {
		t.Fatalf("first Migrate: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatalf("second Migrate should be a no-op: %v", err)
	}
	v, dirty := schemaVersion(t, db)
	if v != 3 || dirty {
		t.Errorf("version/dirty after second run = %d/%v, want 3/false", v, dirty)
	}
}

func TestMigrateRollback(t *testing.T) {
	db, teardown := isolatedDB(t)
	defer teardown()

	if err := database.Migrate(db); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	// Roll back the last migration (0003: the strategy field and dual index).
	if err := database.MigrateDown(db, 1); err != nil {
		t.Fatalf("MigrateDown: %v", err)
	}
	v, dirty := schemaVersion(t, db)
	if v != 2 || dirty {
		t.Errorf("version/dirty after down = %d/%v, want 2/false", v, dirty)
	}
	// Verify table has no strategy column
	var count int
	if err := db.Raw("SELECT count(*) FROM information_schema.columns WHERE table_name='audit_runs' AND column_name='strategy'").Row().Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Error("strategy column should be dropped after rollback")
	}

	// Migrating forward again restores it.
	if err := database.Migrate(db); err != nil {
		t.Fatalf("Migrate after rollback: %v", err)
	}
	if !db.Migrator().HasIndex("audit_runs", "uq_audit_runs_inflight") {
		t.Error("uq_audit_runs_inflight should exist after migrating forward again")
	}
}
