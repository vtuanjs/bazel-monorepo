-- +goose Up
-- Vietnam administrative divisions: provinces > districts > wards.
--
-- Deliberately GLOBAL reference data — no org_id. Unlike every other table in
-- this service these rows are not tenant-owned: the province list is the same
-- for every org. Legacy OMS and TMS each kept their own copy of these three
-- collections (apps/{oms,tms}-service/src/libs/modules/location/schemas);
-- the unified service holds one.
--
-- The primary key is the official division code (Mongo `_id`, e.g. '01'), not
-- a generated uuid, so the codes stay stable across the data migration and
-- `parent_code` keeps working as a foreign key.
--
-- third_party_logistic carries per-carrier code mappings (GHN, Ninjavan) used
-- when handing an address to a 3PL; kept as JSONB because its shape is driven
-- by each carrier's API.

CREATE TABLE IF NOT EXISTS provinces (
    id                   TEXT        NOT NULL,
    name                 TEXT        NOT NULL,
    name_with_type       TEXT,
    type                 TEXT,
    slug                 TEXT,
    lat                  DOUBLE PRECISION,
    long                 DOUBLE PRECISION,
    third_party_logistic JSONB,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (id)
);
CREATE INDEX IF NOT EXISTS ix_provinces_name ON provinces(name);

CREATE TABLE IF NOT EXISTS districts (
    id                   TEXT        NOT NULL,
    parent_code          TEXT        NOT NULL REFERENCES provinces(id),
    name                 TEXT        NOT NULL,
    name_with_type       TEXT,
    type                 TEXT,
    slug                 TEXT,
    path                 TEXT,
    path_with_type       TEXT,
    latitude             DOUBLE PRECISION,
    longitude            DOUBLE PRECISION,
    third_party_logistic JSONB,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (id)
);
CREATE INDEX IF NOT EXISTS ix_districts_parent ON districts(parent_code, name);

-- Legacy District carried a denormalised `wards: string[]`; it is derivable
-- from this table and is not reproduced.
CREATE TABLE IF NOT EXISTS wards (
    id                   TEXT        NOT NULL,
    parent_code          TEXT        NOT NULL REFERENCES districts(id),
    name                 TEXT,
    name_with_type       TEXT,
    type                 TEXT,
    slug                 TEXT,
    path                 TEXT,
    path_with_type       TEXT,
    latitude             DOUBLE PRECISION,
    longitude            DOUBLE PRECISION,
    third_party_logistic JSONB,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (id)
);
CREATE INDEX IF NOT EXISTS ix_wards_parent ON wards(parent_code, name);

-- +goose Down
DROP TABLE IF EXISTS wards;
DROP TABLE IF EXISTS districts;
DROP TABLE IF EXISTS provinces;
