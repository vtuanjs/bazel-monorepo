-- +goose Up

CREATE TABLE config_keys (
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

CREATE TABLE org_configs (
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
