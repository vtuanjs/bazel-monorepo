-- +goose Up

CREATE TABLE feature_flags (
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

CREATE TABLE feature_flag_orgs (
  id              TEXT        UNIQUE NOT NULL DEFAULT uuid_generate_v7(),
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_by_id   TEXT        REFERENCES users(id),
  feature_flag_id TEXT        NOT NULL REFERENCES feature_flags(id),
  org_id          TEXT        NOT NULL REFERENCES organizations(id),
  PRIMARY KEY (feature_flag_id, org_id)
);

-- +goose Down

DROP TABLE IF EXISTS feature_flag_orgs;
DROP TABLE IF EXISTS feature_flags;
