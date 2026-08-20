-- Dual-strategy tracking: record whether a run audited the mobile or desktop
-- experience so history can be compared per device instead of mixed together.
-- Existing rows default to 'mobile' (the previous hardcoded strategy).
ALTER TABLE audit_runs ADD COLUMN strategy VARCHAR(20) NOT NULL DEFAULT 'mobile';

-- Allow one in-flight (pending/running) audit per (url, strategy) so a mobile
-- and a desktop run can execute concurrently, while still blocking duplicate
-- runs of the same strategy against the same URL.
DROP INDEX IF EXISTS uq_audit_runs_inflight;
CREATE UNIQUE INDEX IF NOT EXISTS uq_audit_runs_inflight
    ON audit_runs (url_id, strategy)
    WHERE status IN ('pending', 'running');