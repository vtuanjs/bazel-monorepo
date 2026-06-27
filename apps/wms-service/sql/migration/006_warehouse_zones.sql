-- +goose Up
CREATE TABLE IF NOT EXISTS warehouse_zones (
    id            TEXT        NOT NULL DEFAULT gen_random_uuid(),
    org_id        TEXT        NOT NULL,
    name          TEXT        NOT NULL,
    code          TEXT        NOT NULL,
    remark        TEXT,
    total_rows    INT         NOT NULL DEFAULT 0,
    total_columns INT         NOT NULL DEFAULT 0,
    total_levels  INT         NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by_id TEXT,
    updated_by_id TEXT,
    deleted_at    TIMESTAMPTZ,
    version       INT         NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_warehouse_zones_org_code ON warehouse_zones(org_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS ix_warehouse_zones_org ON warehouse_zones(org_id) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS warehouse_zones;
