-- In flight rollback: if dual-strategy tracking left two in-flight runs for
-- the same url (one mobile, one desktop), the per-url partial index would
-- violate. Mark the later strategy run as failed first so the index
-- restoration can succeed.
UPDATE audit_runs o
SET    status = 'failed',
       error_message = 'rolled back to single-strategy schema'
WHERE  id IN (
    SELECT id FROM (
        SELECT id, url_id, row_number() OVER (
            PARTITION BY url_id
            ORDER BY triggered_at DESC
        ) AS rn
        FROM audit_runs
        WHERE status IN ('pending', 'running')
          AND strategy = 'desktop'
    ) sub
    WHERE rn > 0
);

DROP INDEX IF EXISTS uq_audit_runs_inflight;
CREATE UNIQUE INDEX IF NOT EXISTS uq_audit_runs_inflight
    ON audit_runs (url_id)
    WHERE status IN ('pending', 'running');

ALTER TABLE audit_runs DROP COLUMN strategy;