-- +goose Up
-- Per-user UI/preferences bag, one row per (org, user). Identical module in
-- all three legacy services (OMS/WMS/TMS `user.setting`), unified here.
--
-- `setting` is an open key/value document written one key at a time
-- (legacy: `setting.<key> = <data>`), so it stays JSONB rather than being
-- normalised — the keys are frontend-defined and change without a migration.
CREATE TABLE IF NOT EXISTS user_settings (
    id            TEXT        NOT NULL DEFAULT gen_random_uuid(),
    org_id        TEXT        NOT NULL,
    user_id       TEXT        NOT NULL,
    setting       JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by_id TEXT,
    updated_by_id TEXT,
    deleted_at    TIMESTAMPTZ,
    version       INT         NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

-- The upsert target: one settings document per user per org.
CREATE UNIQUE INDEX IF NOT EXISTS uq_user_settings_org_user
    ON user_settings(org_id, user_id);

-- +goose Down
DROP TABLE IF EXISTS user_settings;
