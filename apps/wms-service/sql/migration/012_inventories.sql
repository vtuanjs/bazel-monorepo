-- +goose Up
CREATE TYPE inventory_trans_type AS ENUM (
    'TRANSFER_IN', 'TRANSFER_OUT', 'PICK', 'PUT', 'INBOUND_IN', 'INBOUND_OUT',
    'PACKING_IN', 'PACKING_OUT', 'OUTBOUND_IN', 'OUTBOUND_OUT', 'ADJUST_IN', 'ADJUST_OUT'
);

-- inventories: current stock balance master (one row per distinct stock unit).
CREATE TABLE IF NOT EXISTS inventories (
    id                   TEXT        NOT NULL DEFAULT gen_random_uuid(),
    org_id               TEXT        NOT NULL,
    item_received_date   TIMESTAMPTZ,
    batch_no             TEXT,
    customer_id          TEXT,
    customer_code        TEXT,
    item_code            TEXT,
    item_package_hu      JSONB,
    item_name            TEXT,
    item_production_date TIMESTAMPTZ,
    item_expiry_date     TIMESTAMPTZ,
    quantity             NUMERIC     NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    ref_id               TEXT,
    ref_code             TEXT,
    lot_no               TEXT,
    volume               NUMERIC,
    weight               NUMERIC,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by_id        TEXT,
    updated_by_id        TEXT,
    deleted_at           TIMESTAMPTZ,
    version              INT         NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);
CREATE INDEX ix_inventories_item ON inventories (org_id, item_code, (item_package_hu ->> 'id'));

-- inventory_trans: immutable stock ledger; signed quantity deltas.
CREATE TABLE IF NOT EXISTS inventory_trans (
    id                   TEXT                 NOT NULL DEFAULT gen_random_uuid(),
    org_id               TEXT                 NOT NULL,
    inventory_id         TEXT,
    weight               NUMERIC,
    volume               NUMERIC,
    item_received_date   TIMESTAMPTZ,
    batch_no             TEXT,
    customer_id          TEXT,
    customer_code        TEXT,
    item_code            TEXT,
    item_package_hu      JSONB,
    item_production_date TIMESTAMPTZ,
    item_expiry_date     TIMESTAMPTZ,
    location_id          TEXT,
    location_code        TEXT,
    quantity             NUMERIC              NOT NULL,
    type                 inventory_trans_type NOT NULL,
    ref_id               TEXT,
    ref_code             TEXT,
    transaction_id       TEXT                 NOT NULL,
    rfids                TEXT[],
    pick_package_hu_id   TEXT,
    pick_quantity        NUMERIC,
    lot_no               TEXT,
    created_at           TIMESTAMPTZ          NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ          NOT NULL DEFAULT NOW(),
    created_by_id        TEXT,
    updated_by_id        TEXT,
    deleted_at           TIMESTAMPTZ,
    version              INT                  NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uq_inv_trans_txid ON inventory_trans (org_id, transaction_id);
CREATE INDEX ix_inv_trans_item ON inventory_trans (org_id, item_code);
CREATE INDEX ix_inv_trans_inventory ON inventory_trans (org_id, inventory_id);

-- inventory_period: daily closing-stock snapshot (upsert once/day).
CREATE TABLE IF NOT EXISTS inventory_period (
    id               TEXT        NOT NULL DEFAULT gen_random_uuid(),
    org_id           TEXT        NOT NULL,
    start_period     TIMESTAMPTZ,
    end_period       TIMESTAMPTZ,
    customer_id      TEXT,
    customer_code    TEXT,
    item_code        TEXT,
    item_package_hu  JSONB,
    period           TEXT,
    import_in_period NUMERIC,
    export_in_period NUMERIC,
    start_stock      NUMERIC,
    end_stock        NUMERIC,
    locations        JSONB,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by_id    TEXT,
    updated_by_id    TEXT,
    deleted_at       TIMESTAMPTZ,
    version          INT         NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uq_inv_period ON inventory_period (org_id, item_code, (item_package_hu ->> 'id'), period);

-- +goose Down
DROP TABLE IF EXISTS inventory_period;
DROP TABLE IF EXISTS inventory_trans;
DROP TABLE IF EXISTS inventories;
DROP TYPE IF EXISTS inventory_trans_type;
