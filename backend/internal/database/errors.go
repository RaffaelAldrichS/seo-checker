package database

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

// SQLSTATE codes (https://www.postgresql.org/docs/current/errcodes-appendix.html).
const (
	sqlStateUniqueViolation = "23505"
)

// IsUniqueViolation reports whether err is a PostgreSQL unique-violation error
// (SQLSTATE 23505), possibly wrapped by GORM (which maps 23505 to
// gorm.ErrDuplicatedKey). Used to map DB-level constraint races (e.g. the
// inflight-audit partial unique index) into a 409 response.
func IsUniqueViolation(err error) bool {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == sqlStateUniqueViolation
	}
	return false
}
