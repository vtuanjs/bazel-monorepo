-- +goose Up
CREATE TYPE product_type AS ENUM ('MATERIAL', 'PRODUCT', 'COMBO');
CREATE TYPE storage_type AS ENUM ('NORMAL', 'COLD', 'FROZEN');

CREATE TABLE IF NOT EXISTS products (
    id              TEXT         NOT NULL DEFAULT gen_random_uuid(),
    org_id          TEXT         NOT NULL,
    name            TEXT         NOT NULL,
    code            TEXT,
    sku             TEXT,
    barcode         TEXT,
    product_type    product_type NOT NULL DEFAULT 'PRODUCT',
    storage_type    storage_type NOT NULL DEFAULT 'NORMAL',
    uom             TEXT,
    weight          DOUBLE PRECISION,
    additional_uoms JSONB,
    combo_items     JSONB,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    created_by_id   TEXT,
    updated_by_id   TEXT,
    deleted_at      TIMESTAMPTZ,
    version         INT          NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);
CREATE INDEX IF NOT EXISTS ix_products_org ON products(org_id) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS products;
DROP TYPE IF EXISTS storage_type;
DROP TYPE IF EXISTS product_type;
