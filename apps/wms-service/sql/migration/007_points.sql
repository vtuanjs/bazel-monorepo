-- +goose Up
CREATE TABLE IF NOT EXISTS points (
    id            TEXT             NOT NULL DEFAULT gen_random_uuid(),
    org_id        TEXT             NOT NULL,
    name          TEXT             NOT NULL,
    code          TEXT             NOT NULL,
    latitude      DOUBLE PRECISION,
    longitude     DOUBLE PRECISION,
    address       TEXT,
    remark        TEXT,
    created_at    TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
    created_by_id TEXT,
    updated_by_id TEXT,
    deleted_at    TIMESTAMPTZ,
    version       INT              NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_points_org_code ON points(org_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS ix_points_org ON points(org_id) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS points;
