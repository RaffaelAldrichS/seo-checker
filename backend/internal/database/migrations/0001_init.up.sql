CREATE TABLE IF NOT EXISTS urls (
    id                    UUID PRIMARY KEY,
    label                 VARCHAR(100) NOT NULL,
    url                   TEXT NOT NULL,
    check_interval_minutes INTEGER NOT NULL DEFAULT 1440,
    is_active             BOOLEAN NOT NULL DEFAULT true,
    last_audit_at         TIMESTAMPTZ,
    created_at            TIMESTAMPTZ NOT NULL,
    updated_at            TIMESTAMPTZ NOT NULL,
    CONSTRAINT urls_url_key UNIQUE (url)
);

CREATE TABLE IF NOT EXISTS audit_runs (
    id                   UUID PRIMARY KEY,
    url_id               UUID NOT NULL REFERENCES urls (id) ON DELETE CASCADE,
    triggered_at         TIMESTAMPTZ NOT NULL,
    performance_score    DOUBLE PRECISION,
    accessibility_score  DOUBLE PRECISION,
    best_practices_score DOUBLE PRECISION,
    seo_score            DOUBLE PRECISION,
    lcp                  DOUBLE PRECISION,
    cls                  DOUBLE PRECISION,
    tbt                  DOUBLE PRECISION,
    inp                  DOUBLE PRECISION,
    ttfb                 DOUBLE PRECISION,
    fcp                  DOUBLE PRECISION,
    raw_json             JSONB,
    source               VARCHAR(20) NOT NULL DEFAULT 'api',
    status               VARCHAR(20) NOT NULL DEFAULT 'pending',
    error_message        TEXT,
    created_at           TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_audit_runs_url_triggered ON audit_runs (url_id, triggered_at);