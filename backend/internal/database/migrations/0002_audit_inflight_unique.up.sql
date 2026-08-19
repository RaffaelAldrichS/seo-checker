-- Enforces at most one in-flight (pending/running) audit per URL at the
-- database level. The application also pre-checks, but the constraint is the
-- hard guarantee against concurrent double-trigger races.
CREATE UNIQUE INDEX IF NOT EXISTS uq_audit_runs_inflight
    ON audit_runs (url_id)
    WHERE status IN ('pending', 'running');