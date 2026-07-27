-- +goose Up

-- ─── system_settings ─────────────────────────────────────────────────────────
--
-- Per-org credentials for the OMS 3PL integrations. Legacy: the OMS-only
-- `system.setting` module (`SystemSettings` collection). One row holds the
-- current access token for one carrier; a cron job re-mints the token on a
-- schedule and the carrier adapters (Ninjavan, Ahamove) read it back.
--
-- Legacy note: the OMS collection was registered on the *default* Mongoose
-- connection, not `TenancyModule`, so every tenant shared one token document.
-- That is a bug once more than one org holds its own carrier account, so the
-- table is org-scoped here (`06-oms-tms-merge-plan.md` §6: `org_id` on every
-- table). Existing rows must be assigned an org during the ETL.
CREATE TYPE system_setting_type AS ENUM (
    'NINJAVAN_ACCESS_TOKEN',
    'AHAMOVE_ACCESS_TOKEN'
);

CREATE TABLE IF NOT EXISTS system_settings (
    id            TEXT                NOT NULL DEFAULT gen_random_uuid(),
    org_id        TEXT                NOT NULL,
    setting_type  system_setting_type NOT NULL,
    access_token  TEXT                NOT NULL,
    created_at    TIMESTAMPTZ         NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ         NOT NULL DEFAULT NOW(),
    created_by_id TEXT,
    updated_by_id TEXT,
    deleted_at    TIMESTAMPTZ,
    version       INT                 NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

-- One live setting per carrier per org. Also the ON CONFLICT target of the
-- save path, so it is a plain (non-partial) unique index: a partial index
-- cannot be used as an upsert arbiter.
CREATE UNIQUE INDEX IF NOT EXISTS uq_system_settings_org_type
    ON system_settings(org_id, setting_type);

-- ─── migrations ──────────────────────────────────────────────────────────────
--
-- ETL bookkeeping: "has the data migration named <name> already run for
-- <entity> in this org?". Present in all three legacy services (OMS/WMS/TMS
-- `migration`), unified into one table per `06-oms-tms-merge-plan.md` §3.1.
--
-- Deliberately table-only: the legacy module has no controller and no HTTP
-- endpoint. Its two operations (claim a run, mark it complete) are called by
-- the migration scripts themselves, so they belong to the Mongo→Postgres ETL
-- effort (§10.7), which is out of scope for the service build. Adding an RPC
-- surface now would ship an API with no caller.
CREATE TYPE migration_status AS ENUM (
    'IN_PROGRESS',
    'COMPLETED'
);

CREATE TABLE IF NOT EXISTS migrations (
    id            TEXT             NOT NULL DEFAULT gen_random_uuid(),
    org_id        TEXT             NOT NULL,
    name          TEXT             NOT NULL, -- e.g. 'migrationProduct20240101'
    entity        TEXT             NOT NULL, -- legacy ModelTokens value, e.g. 'Products'
    data          JSONB,                     -- free-form run payload/cursor
    status        migration_status NOT NULL DEFAULT 'IN_PROGRESS',
    created_at    TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
    created_by_id TEXT,
    updated_by_id TEXT,
    deleted_at    TIMESTAMPTZ,
    version       INT              NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

-- The claim guard. Legacy indexed (name, entity) uniquely inside each tenant's
-- own database; in one shared database that key has to carry `org_id`.
CREATE UNIQUE INDEX IF NOT EXISTS uq_migrations_org_name_entity
    ON migrations(org_id, name, entity);

-- +goose Down
DROP TABLE IF EXISTS migrations;
DROP TYPE IF EXISTS migration_status;
DROP TABLE IF EXISTS system_settings;
DROP TYPE IF EXISTS system_setting_type;
