-- +goose Up
CREATE TABLE IF NOT EXISTS labels (
    id            TEXT        NOT NULL DEFAULT gen_random_uuid(),
    org_id        TEXT        NOT NULL,
    name          TEXT        NOT NULL,
    code          TEXT        NOT NULL,
    color         TEXT,
    remark        TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by_id TEXT,
    updated_by_id TEXT,
    deleted_at    TIMESTAMPTZ,
    version       INT         NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_labels_org_code ON labels(org_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS ix_labels_org ON labels(org_id) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS labels;
