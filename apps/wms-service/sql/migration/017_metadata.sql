-- +goose Up
-- metadata is per-org reference data shared by the OMS, WMS and TMS domains
-- (legacy: the `metadata` collection duplicated in all three NestJS services).
-- Type values keep their legacy PascalCase spelling for API/data compatibility.
-- VehicleType is TMS-only; Label is WMS-only; the rest are common.
CREATE TYPE metadata_type AS ENUM (
    'ProductUOM', 'ProductType', 'WarehouseType', 'Label', 'ComboUOM', 'VehicleType'
);

CREATE TABLE IF NOT EXISTS metadata (
    id            TEXT          NOT NULL DEFAULT gen_random_uuid(),
    org_id        TEXT          NOT NULL,
    vi            TEXT          NOT NULL,
    en            TEXT          NOT NULL,
    type          metadata_type NOT NULL,
    -- system rows are seeded by ResyncMetadata and are not editable/deletable
    system        BOOLEAN       NOT NULL DEFAULT FALSE,
    abr           TEXT,
    priority      INT,
    "group"       TEXT,
    no            INT           NOT NULL DEFAULT 0,
    extra         JSONB,
    created_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    created_by_id TEXT,
    updated_by_id TEXT,
    deleted_at    TIMESTAMPTZ,
    version       INT           NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

-- Legacy uniqueness: a name (either language) may not repeat within a type.
-- Enforced per-language because the legacy check is `type AND (en OR vi)`.
CREATE UNIQUE INDEX IF NOT EXISTS uq_metadata_org_type_en
    ON metadata(org_id, type, en) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_metadata_org_type_vi
    ON metadata(org_id, type, vi) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS ix_metadata_org_type
    ON metadata(org_id, type) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS metadata;
DROP TYPE IF EXISTS metadata_type;
