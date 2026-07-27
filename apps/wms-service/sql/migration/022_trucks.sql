-- +goose Up
-- trucks is TMS-only master data (legacy `truck` collection in tms-service).
-- It keeps its bare name: no OMS/WMS entity collides with it
-- (06-oms-tms-merge-plan.md §3.2 only prefixes genuine collisions).
--
-- Enum values are the legacy strings verbatim so migrated data and existing API
-- clients keep working (ETruckType / ETrailerType from base-models/transport.ts,
-- ETruckStatus / ETruckGPSProvider from tms-models/truck/enum.ts).

CREATE TYPE truck_type AS ENUM (
    'REFRIGERATED_TRUCKS',
    'DRY_BOX_TRUCKS',
    'CANVAS_BODY_TRUCKS',
    'MEZZANINE_TRUCKS',
    'LORRY_CRANE_TRUCKS',
    'CYLINDER_LIFT_TRUCKS',
    'DUMP_TRUCKS',
    'TANK_TRUCKS',
    'TRACTOR_TRUCKS',
    'VAN_TRUCKS',
    'OTHER_TRUCKS'
);

CREATE TYPE trailer_type AS ENUM (
    'SIDE_KIT_TRAILERS',
    'FLATBED_TRAILERS',
    'LOW_SIDE_KIT_TRAILERS',
    'LOW_BOY_TRAILERS',
    'TANKER_TRAILERS',
    'CONTAINER_20_FT_TRAILERS',
    'CONTAINER_40_FT_TRAILERS',
    'DUMP_TRAILERS',
    'OTHER_TRAILERS'
);

CREATE TYPE truck_status AS ENUM ('ACTIVATED', 'DEACTIVATE');

-- The legacy enum literal for VIETMAP is '  VIETMAP' (two leading spaces — a
-- typo in tms-models/truck/enum.ts). Reproducing it would make every client
-- comparison fail; the value is stored here without the padding.
CREATE TYPE truck_gps_provider AS ENUM (
    'VIETMAP',
    'V_ECOM',
    'VIETTEL',
    'ADSUN',
    'EPOSI',
    'VIETCOM',
    'VIET_TECH',
    'VNET',
    'BINH_AN',
    'BINH_MINH',
    'VIET_GLOBAL',
    'PROTRACK',
    'EUP',
    'VNS',
    'GPS_KHANH_HOI',
    'GPS_ITRACKING',
    'LIKA_GPS',
    'VNETGPS'
);

CREATE TABLE IF NOT EXISTS trucks (
    id                        TEXT               NOT NULL DEFAULT gen_random_uuid(),
    org_id                    TEXT               NOT NULL,
    -- legacy `no`, minted from the counters table (prefix TRK)
    code                      TEXT               NOT NULL,

    -- legacy `general` sub-document, flattened: every field here is filtered,
    -- searched or sorted by the list/report endpoints, so JSONB would cost an
    -- index on each one for nothing.
    truck_plate               TEXT               NOT NULL,
    truck_type                truck_type         NOT NULL,
    trailer_type              trailer_type,
    brand                     TEXT,
    truck_model               TEXT,
    manufacture_date          TIMESTAMPTZ,
    color                     TEXT,
    engine_number             TEXT,
    chassis_number            TEXT,
    gps_provider              truck_gps_provider,
    registration_capacity     DOUBLE PRECISION,
    registration_number       TEXT,
    registration_expiry_date  TIMESTAMPTZ,
    subsidized_effective_date TIMESTAMPTZ,

    -- legacy `specification` sub-document, flattened (capacity min/max filters)
    capacity_by_ton           DOUBLE PRECISION,
    capacity_by_cbm           DOUBLE PRECISION,
    cargo_length              DOUBLE PRECISION, -- cm
    support_fuel              DOUBLE PRECISION, -- liter

    status                    truck_status       NOT NULL DEFAULT 'ACTIVATED',

    -- The four `additional` fields the legacy list/export actually filters or
    -- searches on. The rest of that (deprecated) sub-document duplicates
    -- registration_* above and is carried in `additional` below.
    operation_party           TEXT,
    physical_insurance_no     TEXT,
    physical_insurance_expiry TIMESTAMPTZ,
    bank_expiry               TIMESTAMPTZ,

    -- Snapshots / deprecated embeds -> JSONB (merge plan §4.1, §6.2).
    -- driver: RefDriver snapshot kept in sync by the driver module (the legacy
    --   truck pipeline's syncFromDriver task). Soft reference, no FK.
    -- vehicle / additional: deprecated legacy sub-documents, retained verbatim
    --   so the Mongo->Postgres ETL is lossless. Never queried.
    -- attachment: {vehicleRegistrations[], vehicleInspectionCerts[]} — repeated
    --   file snapshots, not line items, so no child table.
    driver                    JSONB,
    vehicle                   JSONB,
    additional                JSONB,
    attachment                JSONB,

    created_at                TIMESTAMPTZ        NOT NULL DEFAULT NOW(),
    updated_at                TIMESTAMPTZ        NOT NULL DEFAULT NOW(),
    created_by_id             TEXT,
    updated_by_id             TEXT,
    deleted_at                TIMESTAMPTZ,
    version                   INT                NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_trucks_org_code
    ON trucks(org_id, code) WHERE deleted_at IS NULL;

-- Legacy enforced plate uniqueness with a read-then-write in TruckService.create
-- (racy). A partial unique index does it correctly.
CREATE UNIQUE INDEX IF NOT EXISTS uq_trucks_org_plate
    ON trucks(org_id, truck_plate) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS ix_trucks_org_type
    ON trucks(org_id, truck_type) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS ix_trucks_org_status
    ON trucks(org_id, status) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS trucks;
DROP TYPE IF EXISTS truck_gps_provider;
DROP TYPE IF EXISTS truck_status;
DROP TYPE IF EXISTS trailer_type;
DROP TYPE IF EXISTS truck_type;
