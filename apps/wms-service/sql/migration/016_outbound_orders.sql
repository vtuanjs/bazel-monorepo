-- +goose Up
CREATE TYPE wms_status_outbound AS ENUM (
    'DRAFT', 'NEW', 'ACCEPTED', 'PICKING', 'PICKED', 'PACKING', 'PACKED', 'COMPLETED', 'CANCELLED', 'HANDOVER'
);
CREATE TYPE order_type AS ENUM ('B2B', 'B2C', 'B2B_BATCH');
CREATE TYPE order_priority AS ENUM ('URGENT', 'HIGH', 'NORMAL');
CREATE TYPE order_destination AS ENUM ('WAREHOUSE', 'CUSTOMER');
CREATE TYPE transportation_type AS ENUM ('WAREFLEX', 'THIRD_PARTY_LOGISTIC', 'SELF_DELIVERY');
CREATE TYPE third_party_logistic AS ENUM ('GHN', 'LALAMOVE', 'GHTK', 'NINJA_VAN', 'AHAMOVE');
-- outbound_method is referenced by plan.md §1.1 but never actually created by
-- any prior migration; outbound_order_items is its first real consumer.
CREATE TYPE outbound_method AS ENUM ('FIFO', 'FEFO', 'LIFO');

-- order_source already exists (created by migration 015 for inbound_order).

-- outbound_orders: header row for a warehouse outbound (shipping) order.
CREATE TABLE IF NOT EXISTS outbound_orders (
    id                     TEXT                    NOT NULL DEFAULT gen_random_uuid(),
    org_id                 TEXT                    NOT NULL,
    created_at             TIMESTAMPTZ             NOT NULL DEFAULT NOW(),
    updated_at             TIMESTAMPTZ             NOT NULL DEFAULT NOW(),
    created_by_id          TEXT,
    updated_by_id          TEXT,
    deleted_at             TIMESTAMPTZ,
    version                INT                     NOT NULL DEFAULT 1,
    warehouse_code         TEXT                    NOT NULL,
    code                   TEXT                    NOT NULL,
    general                JSONB                   NOT NULL,
    total_count            JSONB,
    total_gross_weight     NUMERIC,
    total_value            NUMERIC,
    total_volume           NUMERIC,
    remark                 TEXT,
    wms_status             wms_status_outbound     NOT NULL DEFAULT 'NEW',
    ref_oms                JSONB,
    source                 order_source            NOT NULL DEFAULT 'WMS',
    allow_create_picklist  BOOLEAN                 DEFAULT FALSE,
    outbound_location      JSONB,
    type                   order_type,
    priority               order_priority,
    priority_number        NUMERIC,
    note                   TEXT,
    transportation         JSONB,
    total_cod              NUMERIC,
    "from"                 JSONB,
    "to"                   JSONB,
    eta                    TIMESTAMPTZ,
    etd                    TIMESTAMPTZ,
    customer               JSONB,
    picklist_id            TEXT,
    picklist_no            TEXT,
    batch_order            JSONB,
    batch_order_id         TEXT,
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uq_outbound_code ON outbound_orders (org_id, code) WHERE deleted_at IS NULL;
CREATE INDEX ix_outbound_batch ON outbound_orders (org_id, batch_order_id);

-- outbound_order_items: one row per line item on an outbound order.
CREATE TABLE IF NOT EXISTS outbound_order_items (
    id                 TEXT        PRIMARY KEY,
    org_id             TEXT        NOT NULL,
    outbound_order_id  TEXT        NOT NULL,
    seq                INT         NOT NULL,
    outbound_method    outbound_method,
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
CREATE INDEX ix_outbound_items_parent ON outbound_order_items (org_id, outbound_order_id);

-- +goose Down
DROP TABLE IF EXISTS outbound_order_items;
DROP TABLE IF EXISTS outbound_orders;
DROP TYPE IF EXISTS outbound_method;
DROP TYPE IF EXISTS third_party_logistic;
DROP TYPE IF EXISTS transportation_type;
DROP TYPE IF EXISTS order_destination;
DROP TYPE IF EXISTS order_priority;
DROP TYPE IF EXISTS order_type;
DROP TYPE IF EXISTS wms_status_outbound;
