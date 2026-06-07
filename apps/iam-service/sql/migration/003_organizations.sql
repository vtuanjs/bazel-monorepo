-- +goose Up

CREATE TABLE IF NOT EXISTS organizations (
    id            TEXT        PRIMARY KEY,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ,
    deleted_at    TIMESTAMPTZ,
    version       INT         NOT NULL DEFAULT 0,
    created_by_id TEXT        REFERENCES users(id),
    updated_by_id TEXT        REFERENCES users(id),

    code          TEXT        NOT NULL UNIQUE,
    name          TEXT        NOT NULL,
    logo_url      TEXT,
    locked        BOOLEAN     NOT NULL DEFAULT FALSE,
    metadata      JSONB,
    address       TEXT,
    owner_id      TEXT        REFERENCES users(id)
);

-- +goose Down

DROP TABLE IF EXISTS organizations;
