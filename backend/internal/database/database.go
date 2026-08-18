package database

import (
	"fmt"
	"log"
	"time"

	"os"

	"github.com/yourhandle/seo-checker/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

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

// AutoMigrate runs GORM schema migration for all models.
func AutoMigrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&models.URL{},
		&models.AuditRun{},
	); err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}
	log.Println("database: migrations applied")
	return nil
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
