-- +goose Up
CREATE TYPE adjust_reason AS ENUM (
    'GOODS_NOT_FOUND', 'SERIOUS_DAMAGE', 'DATA_ENTRY_ERROR', 'LIQUIDATION', 'OTHER'
);

-- adjust_requests: header row for a stock adjustment request.
CREATE TABLE IF NOT EXISTS adjust_requests (
    id            TEXT        NOT NULL DEFAULT gen_random_uuid(),
    org_id        TEXT        NOT NULL,
    code          TEXT,
    remark        TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by_id TEXT,
    updated_by_id TEXT,
    deleted_at    TIMESTAMPTZ,
    version       INT         NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uq_adjust_code ON adjust_requests (org_id, code) WHERE deleted_at IS NULL;

-- adjust_request_items: one row per line item on an adjust request.
CREATE TABLE IF NOT EXISTS adjust_request_items (
    id                 TEXT                 NOT NULL DEFAULT gen_random_uuid(),
    org_id             TEXT                 NOT NULL,
    adjust_request_id  TEXT                 NOT NULL,
    seq                INT                  NOT NULL,
    code               TEXT                 NOT NULL,
    name               TEXT,
    sku                TEXT,
    package_hu         JSONB                NOT NULL,
    location            JSONB                NOT NULL,
    system_quantity    NUMERIC,
    cbm                NUMERIC,
    adjust_type        inventory_trans_type NOT NULL,
    adjust_quantity    NUMERIC              NOT NULL,
    final_quantity     NUMERIC,
    reason             adjust_reason        NOT NULL,
    remark             TEXT,
    adjust_expiry_date TIMESTAMPTZ,
    inventory_id       TEXT                 NOT NULL,
    created_at         TIMESTAMPTZ          NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ          NOT NULL DEFAULT NOW(),
    created_by_id      TEXT,
    updated_by_id      TEXT,
    deleted_at         TIMESTAMPTZ,
    version            INT                  NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);
CREATE INDEX ix_adjust_items_parent ON adjust_request_items (org_id, adjust_request_id);

-- +goose Down
DROP TABLE IF EXISTS adjust_request_items;
DROP TABLE IF EXISTS adjust_requests;
DROP TYPE IF EXISTS adjust_reason;
