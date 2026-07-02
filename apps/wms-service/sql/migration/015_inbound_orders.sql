-- +goose Up
CREATE TYPE wms_status_inbound AS ENUM (
    'DRAFT', 'NEW', 'RECEIVING', 'RECEIVED', 'IN_PROGRESS', 'COMPLETED', 'CANCELLED', 'ACCEPTED'
);
CREATE TYPE quality_control AS ENUM (
    'FULL_RECEIVED', 'FULL_RECEIVED_DAMAGED', 'INSUFFICIENT', 'INSUFFICIENT_DAMAGED', 'RETURN_ALL', 'RETURN_DAMAGED'
);
CREATE TYPE order_source AS ENUM ('WMS', 'OMS');

-- inbound_orders: header row for a warehouse inbound (receiving) order.
CREATE TABLE IF NOT EXISTS inbound_orders (
    id                         TEXT                NOT NULL DEFAULT gen_random_uuid(),
    org_id                     TEXT                NOT NULL,
    created_at                 TIMESTAMPTZ         NOT NULL DEFAULT NOW(),
    updated_at                 TIMESTAMPTZ         NOT NULL DEFAULT NOW(),
    created_by_id              TEXT,
    updated_by_id              TEXT,
    deleted_at                 TIMESTAMPTZ,
    version                    INT                 NOT NULL DEFAULT 1,
    code                       TEXT                NOT NULL,
    warehouse_code             TEXT                NOT NULL,
    warehouse                  JSONB               NOT NULL,
    transporter                JSONB               NOT NULL,
    transportation             JSONB               NOT NULL,
    general                    JSONB               NOT NULL,
    total_count                JSONB,
    total_gross_weight         NUMERIC,
    total_volume               NUMERIC,
    total_value                NUMERIC,
    remark                     TEXT,
    wms_status                 wms_status_inbound  NOT NULL DEFAULT 'NEW',
    qc_status                  quality_control,
    source                     order_source         NOT NULL DEFAULT 'WMS',
    ref_oms                    JSONB,
    allow_create_receipt_note  BOOLEAN             DEFAULT TRUE,
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uq_inbound_code ON inbound_orders (org_id, code) WHERE deleted_at IS NULL;

-- inbound_order_items: one row per line item on an inbound order.
CREATE TABLE IF NOT EXISTS inbound_order_items (
    id                 TEXT        PRIMARY KEY,
    org_id             TEXT        NOT NULL,
    inbound_order_id   TEXT        NOT NULL,
    seq                INT         NOT NULL,
    batch_no           TEXT,
    code               TEXT,
    name               TEXT,
    sku                TEXT,
    barcode            TEXT,
    uom                JSONB,
    package_hu         JSONB,
    item_count         NUMERIC,
    unit_value         NUMERIC,
    total_value        NUMERIC,
    gross_weight       NUMERIC,
    volume             NUMERIC,
    production_date    TIMESTAMPTZ,
    shelf_life         INT,
    expiry_date        TIMESTAMPTZ,
    product_dimension  JSONB,
    product_type       JSONB,
    measure            JSONB
);
CREATE INDEX ix_inbound_items_parent ON inbound_order_items (org_id, inbound_order_id);

-- +goose Down
DROP TABLE IF EXISTS inbound_order_items;
DROP TABLE IF EXISTS inbound_orders;
DROP TYPE IF EXISTS order_source;
DROP TYPE IF EXISTS quality_control;
DROP TYPE IF EXISTS wms_status_inbound;
