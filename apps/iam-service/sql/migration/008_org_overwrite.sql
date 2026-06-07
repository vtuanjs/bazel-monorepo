-- +goose Up

DROP TABLE IF EXISTS org_roles_on_permissions CASCADE;
DROP TABLE IF EXISTS org_roles CASCADE;
DROP TABLE IF EXISTS org_members CASCADE;

CREATE TABLE org_roles (
  id            TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ,
  deleted_at    TIMESTAMPTZ,
  version       INT         NOT NULL DEFAULT 0,
  created_by_id TEXT        REFERENCES users(id),
  updated_by_id TEXT        REFERENCES users(id),
  name          TEXT        NOT NULL,
  is_system     BOOLEAN     NOT NULL DEFAULT FALSE,
  org_id        TEXT        NOT NULL REFERENCES organizations(id),
  description   TEXT,
  UNIQUE (org_id, id)
);

CREATE TABLE org_roles_on_permissions (
  id            TEXT        UNIQUE NOT NULL DEFAULT uuid_generate_v7(),
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_by_id TEXT        REFERENCES users(id),
  role_id       TEXT        NOT NULL REFERENCES org_roles(id),
  permission_id TEXT        NOT NULL REFERENCES permissions(id),
  PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE org_members (
  id              TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at      TIMESTAMPTZ,
  deleted_at      TIMESTAMPTZ,
  version         INT         NOT NULL DEFAULT 0,
  created_by_id   TEXT        REFERENCES users(id),
  updated_by_id   TEXT        REFERENCES users(id),
  org_id          TEXT        NOT NULL REFERENCES organizations(id),
  user_id         TEXT        NOT NULL REFERENCES users(id),
  role_id         TEXT        NOT NULL,
  disabled        BOOLEAN     NOT NULL DEFAULT FALSE,
  job_title       TEXT,
  is_main_contact BOOLEAN,
  UNIQUE (user_id, org_id),
  FOREIGN KEY (org_id, role_id) REFERENCES org_roles (org_id, id)
);

-- +goose Down

DROP TABLE IF EXISTS org_members CASCADE;
DROP TABLE IF EXISTS org_roles_on_permissions CASCADE;
DROP TABLE IF EXISTS org_roles CASCADE;

CREATE TABLE org_roles (
  id            TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ,
  deleted_at    TIMESTAMPTZ,
  version       INT         NOT NULL DEFAULT 0,
  created_by_id TEXT        REFERENCES users(id),
  updated_by_id TEXT        REFERENCES users(id),
  name          TEXT        NOT NULL,
  is_system     BOOLEAN     NOT NULL DEFAULT FALSE,
  org_id        TEXT        NOT NULL REFERENCES organizations(id),
  description   TEXT,
  UNIQUE (org_id, id)
);

CREATE TABLE org_roles_on_permissions (
  id            TEXT        UNIQUE NOT NULL DEFAULT uuid_generate_v7(),
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_by_id TEXT        REFERENCES users(id),
  role_id       TEXT        NOT NULL REFERENCES org_roles(id),
  permission_id TEXT        NOT NULL REFERENCES permissions(id),
  PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE org_members (
  id              TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at      TIMESTAMPTZ,
  deleted_at      TIMESTAMPTZ,
  version         INT         NOT NULL DEFAULT 0,
  created_by_id   TEXT        REFERENCES users(id),
  updated_by_id   TEXT        REFERENCES users(id),
  org_id          TEXT        NOT NULL REFERENCES organizations(id),
  user_id         TEXT        NOT NULL REFERENCES users(id),
  role_id         TEXT        NOT NULL,
  disabled        BOOLEAN     NOT NULL DEFAULT FALSE,
  job_title       TEXT,
  is_main_contact BOOLEAN,
  UNIQUE (user_id, org_id),
  FOREIGN KEY (org_id, role_id) REFERENCES org_roles (org_id, id)
);
