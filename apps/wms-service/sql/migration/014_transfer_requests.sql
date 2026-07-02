-- +goose Up
-- transfer_requests: header row for a stock transfer request (location to location).
CREATE TABLE IF NOT EXISTS transfer_requests (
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
CREATE UNIQUE INDEX uq_transfer_code ON transfer_requests (org_id, code) WHERE deleted_at IS NULL;

-- transfer_request_items: one row per line item on a transfer request.
CREATE TABLE IF NOT EXISTS transfer_request_items (
    id               TEXT        NOT NULL DEFAULT gen_random_uuid(),
    org_id           TEXT        NOT NULL,
    transfer_request_id TEXT     NOT NULL,
    seq              INT         NOT NULL,
    item_code        TEXT,
    name             TEXT,
    sku              TEXT,
    uom              JSONB,
    package_hu       JSONB,
    quantity         NUMERIC,
    from_location    JSONB,
    to_location      JSONB,
    inventory_id     TEXT,
    data             JSONB,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by_id    TEXT,
    updated_by_id    TEXT,
    deleted_at       TIMESTAMPTZ,
    version          INT         NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);
CREATE INDEX ix_transfer_items_parent ON transfer_request_items (org_id, transfer_request_id);

-- +goose Down
DROP TABLE IF EXISTS transfer_request_items;
DROP TABLE IF EXISTS transfer_requests;
