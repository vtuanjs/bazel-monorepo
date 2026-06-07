-- +goose Up

CREATE TABLE IF NOT EXISTS feature_flags (
    id             TEXT        PRIMARY KEY,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ,
    deleted_at     TIMESTAMPTZ,
    version        INT         NOT NULL DEFAULT 0,
    created_by_id  TEXT        REFERENCES users(id),
    updated_by_id  TEXT        REFERENCES users(id),
    name           TEXT        NOT NULL UNIQUE,
    description    TEXT,
    enabled        BOOLEAN     NOT NULL DEFAULT FALSE,
    org_percentage SMALLINT    NOT NULL DEFAULT 0 CHECK (org_percentage BETWEEN 0 AND 100)
);

CREATE TABLE IF NOT EXISTS feature_flag_orgs (
    id              TEXT        UNIQUE NOT NULL DEFAULT uuid_generate_v7(),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by_id   TEXT        REFERENCES users(id),
    feature_flag_id TEXT        NOT NULL REFERENCES feature_flags(id),
    org_id          TEXT        NOT NULL REFERENCES organizations(id),
    PRIMARY KEY (feature_flag_id, org_id)
);

CREATE TABLE IF NOT EXISTS config_keys (
    id            TEXT        PRIMARY KEY,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ,
    deleted_at    TIMESTAMPTZ,
    version       INT         NOT NULL DEFAULT 0,
    created_by_id TEXT        REFERENCES users(id),
    updated_by_id TEXT        REFERENCES users(id),
    name          TEXT        NOT NULL UNIQUE,
    description   TEXT,
    value_type    TEXT        NOT NULL DEFAULT 'string'
);

CREATE TABLE IF NOT EXISTS org_configs (
    id            TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ,
    deleted_at    TIMESTAMPTZ,
    version       INT         NOT NULL DEFAULT 0,
    created_by_id TEXT        REFERENCES users(id),
    updated_by_id TEXT        REFERENCES users(id),
    org_id        TEXT        NOT NULL REFERENCES organizations(id),
    key_id        TEXT        NOT NULL REFERENCES config_keys(id),
    value         TEXT        NOT NULL,
    UNIQUE (org_id, key_id)
);

-- +goose Down

DROP TABLE IF EXISTS org_configs;
DROP TABLE IF EXISTS config_keys;
DROP TABLE IF EXISTS feature_flag_orgs;
DROP TABLE IF EXISTS feature_flags;
