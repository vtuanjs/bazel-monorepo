-- +goose Up
CREATE TABLE IF NOT EXISTS warehouse_locations (
    id                TEXT        NOT NULL DEFAULT gen_random_uuid(),
    org_id            TEXT        NOT NULL,
    warehouse_zone_id TEXT        NOT NULL,
    name              TEXT        NOT NULL,
    code              TEXT        NOT NULL,
    row_no            INT         NOT NULL DEFAULT 0,
    column_no         INT         NOT NULL DEFAULT 0,
    level_no          INT         NOT NULL DEFAULT 0,
    remark            TEXT,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by_id     TEXT,
    updated_by_id     TEXT,
    deleted_at        TIMESTAMPTZ,
    version           INT         NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_warehouse_locations_zone_code ON warehouse_locations(warehouse_zone_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS ix_warehouse_locations_org ON warehouse_locations(org_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS ix_warehouse_locations_zone ON warehouse_locations(warehouse_zone_id) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS warehouse_locations;
