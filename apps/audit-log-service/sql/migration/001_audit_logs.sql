-- +goose Up

CREATE TABLE IF NOT EXISTS audit_logs (
    id           TEXT        PRIMARY KEY,
    trace_id     TEXT        NOT NULL DEFAULT '',
    url          TEXT        NOT NULL DEFAULT '',
    header       JSONB       NOT NULL DEFAULT '{}',
    request      JSONB       NOT NULL DEFAULT '{}',
    response     JSONB       NOT NULL DEFAULT '{}',
    status       TEXT        NOT NULL DEFAULT '',
    err          TEXT        NOT NULL DEFAULT '',
    requested_at TIMESTAMPTZ NOT NULL,
    responded_at TIMESTAMPTZ NOT NULL,
    duration     BIGINT      NOT NULL DEFAULT 0,
    org_id       TEXT        NOT NULL DEFAULT '',
    user_id      TEXT,
    source       TEXT        NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_requested_at ON audit_logs (requested_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_logs_org_id       ON audit_logs (org_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_trace_id     ON audit_logs (trace_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_user_id      ON audit_logs (user_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_source       ON audit_logs (source);

-- +goose Down

DROP TABLE IF EXISTS audit_logs;
