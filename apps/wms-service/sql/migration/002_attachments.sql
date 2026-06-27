-- +goose Up
CREATE TABLE IF NOT EXISTS attachments (
    id            TEXT        NOT NULL DEFAULT gen_random_uuid(),
    org_id        TEXT        NOT NULL,
    ref_id        TEXT        NOT NULL,
    ref_type      TEXT        NOT NULL,
    seq           INT         NOT NULL DEFAULT 0,
    url           TEXT        NOT NULL,
    name          TEXT        NOT NULL,
    file_type     TEXT,
    size          BIGINT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by_id TEXT,
    updated_by_id TEXT,
    deleted_at    TIMESTAMPTZ,
    version       INT         NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    UNIQUE (org_id, ref_id, ref_type, seq)
);

-- +goose Down
DROP TABLE IF EXISTS attachments;
