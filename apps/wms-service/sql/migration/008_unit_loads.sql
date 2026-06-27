-- +goose Up
CREATE TYPE unit_load_status AS ENUM ('DRAFT', 'ACTIVE', 'CLOSED');

CREATE TABLE IF NOT EXISTS unit_loads (
    id            TEXT             NOT NULL DEFAULT gen_random_uuid(),
    org_id        TEXT             NOT NULL,
    code          TEXT             NOT NULL,
    status        unit_load_status NOT NULL DEFAULT 'DRAFT',
    items         JSONB,
    created_at    TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
    created_by_id TEXT,
    updated_by_id TEXT,
    deleted_at    TIMESTAMPTZ,
    version       INT              NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    UNIQUE (org_id, code)
);

-- +goose Down
DROP TABLE IF EXISTS unit_loads;
DROP TYPE IF EXISTS unit_load_status;
