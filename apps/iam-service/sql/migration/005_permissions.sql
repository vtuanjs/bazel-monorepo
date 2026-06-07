-- +goose Up

CREATE TABLE permissions (
  id            TEXT        PRIMARY KEY,
  name          TEXT        NOT NULL,
  type          TEXT        NOT NULL,
  display_order INT         NOT NULL DEFAULT 50,
  deleted_at    TIMESTAMPTZ
);

CREATE TABLE internal_permissions (
  id            TEXT        PRIMARY KEY,
  name          TEXT        NOT NULL,
  type          TEXT        NOT NULL,
  display_order INT         NOT NULL DEFAULT 50,
  deleted_at    TIMESTAMPTZ
);

-- +goose Down

DROP TABLE IF EXISTS internal_permissions;
DROP TABLE IF EXISTS permissions;
