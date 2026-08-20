package database

import (
	"embed"
	"fmt"
	"log"
	"time"

	"os"

	"github.com/RaffaelAldrichS/baseline-seo-checker/internal/models"
	migrate "github.com/golang-migrate/migrate/v4"
	migrationpgx "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Connect opens a connection to Postgres and returns db + a cleanup function.
func Connect(dsn string) (*gorm.DB, func() error, error) {
	logLevel := logger.Info
	if os.Getenv("GIN_MODE") == "release" {
		logLevel = logger.Silent
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, nil, fmt.Errorf("open db: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, fmt.Errorf("get sql.DB: %w", err)
	}

	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	cleanup := func() error {
		return sqlDB.Close()
	}

	return db, cleanup, nil
}

// Migrate applies the embedded SQL migrations forward. Tracked versions live
// in schema_migrations; running it at every startup is safe (no-op when the
// schema is already up to date). This is the canonical schema path for both
// development and production, replacing GORM AutoMigrate.
func Migrate(db *gorm.DB) error {
	m, err := migrateInstance(db)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migrate: %w", err)
	}
	log.Println("database: migrations applied")
	return nil
}

// MigrateDown rolls back the given number of migration steps (used for the
// rollback path and rollback tests). steps must be > 0.
func MigrateDown(db *gorm.DB, steps int) error {
	if steps <= 0 {
		return fmt.Errorf("MigrateDown steps must be positive, got %d", steps)
	}
	m, err := migrateInstance(db)
	if err != nil {
		return fmt.Errorf("migrate down: %w", err)
	}
	if err := m.Steps(-steps); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migrate down: %w", err)
	}
	return nil
}

func migrateInstance(db *gorm.DB) (*migrate.Migrate, error) {
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql.DB: %w", err)
	}

	src, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		return nil, fmt.Errorf("open migration source: %w", err)
	}

	driver, err := migrationpgx.WithInstance(sqlDB, &migrationpgx.Config{})
	if err != nil {
		return nil, fmt.Errorf("create migration driver: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", src, "postgres", driver)
	if err != nil {
		return nil, fmt.Errorf("init migrate: %w", err)
	}

	// NOTE: we deliberately do NOT call m.Close(). The pgx migration driver
	// takes over the *sql.DB shared with GORM, and closing the migrate instance
	// would close that shared handle out from under the application.
	return m, nil
}

// PruneOldRawJSON nulls the full raw_json on audit runs older than cutoff,
// keeping the aggregated scores and Core Web Vitals so history stays intact
// while the database stops growing without bound. Returns rows updated.
func PruneOldRawJSON(db *gorm.DB, cutoff time.Time) (int64, error) {
	res := db.Model(&models.AuditRun{}).
		Where("raw_json IS NOT NULL AND triggered_at < ?", cutoff).
		Update("raw_json", nil)
	if res.Error != nil {
		return 0, fmt.Errorf("prune old raw json: %w", res.Error)
	}
	if res.RowsAffected > 0 {
		log.Printf("database: pruned raw_json from %d old audit run(s)", res.RowsAffected)
	}
	return res.RowsAffected, nil
}

// RecoverStaleRuns marks audit runs stuck in pending/running for longer than
// maxAge as failed. Runs left half-finished by a crashed worker would otherwise
// block the scheduler from ever re-auditing that URL. Returns the number of
// runs recovered.
func RecoverStaleRuns(db *gorm.DB, maxAge time.Duration) (int64, error) {
	cutoff := time.Now().Add(-maxAge)
	msg := "recovered: process restarted before audit completed"
	res := db.Model(&models.AuditRun{}).
		Where("status IN ? AND triggered_at < ?", []string{"pending", "running"}, cutoff).
		Updates(models.AuditRun{
			Status:       "failed",
			ErrorMessage: &msg,
		})
	if res.Error != nil {
		return 0, fmt.Errorf("recover stale runs: %w", res.Error)
	}
	if res.RowsAffected > 0 {
		log.Printf("database: recovered %d stale audit run(s)", res.RowsAffected)
	}
	return res.RowsAffected, nil
}
