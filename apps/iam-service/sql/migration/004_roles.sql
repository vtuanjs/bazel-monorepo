-- +goose Up

CREATE TABLE IF NOT EXISTS roles (
    id            TEXT        PRIMARY KEY,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ,
    deleted_at    TIMESTAMPTZ,
    version       INT         NOT NULL DEFAULT 0,
    created_by_id TEXT        REFERENCES users(id),
    updated_by_id TEXT        REFERENCES users(id),

    name          TEXT        UNIQUE NOT NULL,
    "group"       TEXT        NOT NULL,
    description   TEXT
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
    role_id         TEXT        NOT NULL REFERENCES roles(id),

    disabled        BOOLEAN     NOT NULL DEFAULT FALSE,
    job_title       TEXT,
    is_main_contact BOOLEAN,

    UNIQUE (user_id, org_id)
);

-- +goose Down

DROP TABLE IF EXISTS org_members;
DROP TABLE IF EXISTS roles;
