-- +goose Up
CREATE TYPE checking_status AS ENUM ('DRAFT', 'CHECKING', 'APPROVED', 'REJECTED');

CREATE TABLE IF NOT EXISTS checkings (
    id              TEXT            NOT NULL DEFAULT gen_random_uuid(),
    org_id          TEXT            NOT NULL,
    code            TEXT            NOT NULL,
    status          checking_status NOT NULL DEFAULT 'DRAFT',
    vehicle_plate   TEXT,
    driver_name     TEXT,
    driver_phone    TEXT,
    driver_id_no    TEXT,
    scheduled_at    TIMESTAMPTZ,
    checked_at      TIMESTAMPTZ,
    remark          TEXT,
    created_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    created_by_id   TEXT,
    updated_by_id   TEXT,
    deleted_at      TIMESTAMPTZ,
    version         INT             NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_checkings_org_code ON checkings(org_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS ix_checkings_org ON checkings(org_id) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS checkings;
DROP TYPE IF EXISTS checking_status;
