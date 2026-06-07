-- +goose Up

CREATE TABLE IF NOT EXISTS permissions (
    id            TEXT        PRIMARY KEY,
    name          TEXT        NOT NULL,
    type          TEXT        NOT NULL,
    display_order INT         NOT NULL DEFAULT 50,
    deleted_at    TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS internal_permissions (
    id            TEXT        PRIMARY KEY,
    name          TEXT        NOT NULL,
    type          TEXT        NOT NULL,
    display_order INT         NOT NULL DEFAULT 50,
    deleted_at    TIMESTAMPTZ
);

-- Internal (platform) roles — not scoped to any org
CREATE TABLE IF NOT EXISTS internal_roles (
    id            TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ,
    deleted_at    TIMESTAMPTZ,
    version       INT         NOT NULL DEFAULT 0,
    created_by_id TEXT        REFERENCES users(id),
    updated_by_id TEXT        REFERENCES users(id),

    name          TEXT        NOT NULL,
    description   TEXT,
    is_system     BOOLEAN     NOT NULL DEFAULT FALSE
);

CREATE TABLE IF NOT EXISTS internal_roles_on_permissions (
    id            TEXT        UNIQUE NOT NULL DEFAULT uuid_generate_v7(),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by_id TEXT        REFERENCES users(id),

    role_id       TEXT        NOT NULL REFERENCES internal_roles(id),
    permission_id TEXT        NOT NULL REFERENCES internal_permissions(id),

    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE IF NOT EXISTS internal_role_users (
    id            TEXT        PRIMARY KEY DEFAULT uuid_generate_v7(),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ,
    deleted_at    TIMESTAMPTZ,
    version       INT         NOT NULL DEFAULT 0,
    created_by_id TEXT        REFERENCES users(id),
    updated_by_id TEXT        REFERENCES users(id),

    user_id       TEXT        NOT NULL REFERENCES users(id),
    role_id       TEXT        NOT NULL REFERENCES internal_roles(id),

    UNIQUE (user_id, role_id)
);

-- Org-scoped roles
CREATE TABLE IF NOT EXISTS org_roles (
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

CREATE TABLE IF NOT EXISTS org_roles_on_permissions (
    id            TEXT        UNIQUE NOT NULL DEFAULT uuid_generate_v7(),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by_id TEXT        REFERENCES users(id),

    role_id       TEXT        NOT NULL REFERENCES org_roles(id),
    permission_id TEXT        NOT NULL REFERENCES permissions(id),

    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE IF NOT EXISTS org_members (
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
    FOREIGN KEY (org_id, role_id) REFERENCES org_roles(org_id, id)
);

-- +goose Down

DROP TABLE IF EXISTS org_members;
DROP TABLE IF EXISTS org_roles_on_permissions;
DROP TABLE IF EXISTS org_roles;
DROP TABLE IF EXISTS internal_role_users;
DROP TABLE IF EXISTS internal_roles_on_permissions;
DROP TABLE IF EXISTS internal_roles;
DROP TABLE IF EXISTS internal_permissions;
DROP TABLE IF EXISTS permissions;
