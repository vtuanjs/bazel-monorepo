-- +goose Up
CREATE TYPE partner_type AS ENUM ('CUSTOMER', 'SUPPLIER', 'BOTH');

CREATE TABLE IF NOT EXISTS partners (
    id            TEXT         NOT NULL DEFAULT gen_random_uuid(),
    org_id        TEXT         NOT NULL,
    name          TEXT         NOT NULL,
    code          TEXT         NOT NULL,
    partner_type  partner_type NOT NULL DEFAULT 'BOTH',
    phone         TEXT,
    email         TEXT,
    address       TEXT,
    tax_code      TEXT,
    remark        TEXT,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    created_by_id TEXT,
    updated_by_id TEXT,
    deleted_at    TIMESTAMPTZ,
    version       INT          NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_partners_org_code ON partners(org_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS ix_partners_org ON partners(org_id) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS partners;
DROP TYPE IF EXISTS partner_type;
