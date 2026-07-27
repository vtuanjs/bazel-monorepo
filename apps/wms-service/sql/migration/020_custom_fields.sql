-- +goose Up
-- custom_fields / custom_field_mappings are the per-org user-defined form fields
-- shared by the WMS and TMS domains (legacy: the `custom.field` and
-- `custom.field.mapping` modules, duplicated near-identically in both NestJS
-- services). Enum values keep their legacy spelling verbatim.

-- Union of the WMS and TMS ECustomFieldType enums.
--   WMS-only: SIGNATURE          TMS-only: DATE_RANGE_PICKER, ADDRESS
CREATE TYPE custom_field_type AS ENUM (
    'TEXT',
    'NUMBER',
    'SELECT',
    'DATE',
    'TIME',
    'DATE_TIME',
    'DATE_RANGE_PICKER',
    'RANGE_PICKER',
    'CHECKBOX',
    'RADIO',
    'ATTACHMENT',
    'ADDRESS',
    'PHONE',
    'EMAIL',
    'SWITCH',
    'NOTE',
    'SIGNATURE'
);

-- ECustomFieldMappingType. TMS never modelled this (its mappings are all
-- plain fields), so FIELD is the default and the TMS behaviour is the
-- type = 'FIELD' slice of the unified table.
CREATE TYPE custom_field_mapping_type AS ENUM ('FIELD', 'SIGNATURE');

-- Union of the WMS and TMS EEntity enums — the document/aggregate a mapping
-- attaches its fields to.
--   WMS: ReceiptNote, PutAwayNote, Picklist, DeliveryNote
--   TMS: Partner, Driver, Truck, Order, Shipment, SubOrder
CREATE TYPE custom_field_entity AS ENUM (
    'ReceiptNote',
    'PutAwayNote',
    'Picklist',
    'DeliveryNote',
    'Partner',
    'Driver',
    'Truck',
    'Order',
    'Shipment',
    'SubOrder'
);

CREATE TABLE IF NOT EXISTS custom_fields (
    id            TEXT              NOT NULL DEFAULT gen_random_uuid(),
    org_id        TEXT              NOT NULL,
    name          TEXT              NOT NULL,
    type          custom_field_type NOT NULL,
    -- ExtraData: {selectConfig, checkboxConfig, radioConfig, numberConfig,
    -- attachmentConfig} — schema-less by design in both legacy services.
    extra_data    JSONB,
    created_at    TIMESTAMPTZ       NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ       NOT NULL DEFAULT NOW(),
    created_by_id TEXT,
    updated_by_id TEXT,
    deleted_at    TIMESTAMPTZ,
    version       INT               NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

-- Legacy identity was the Mongo `_id` = `${type}_${name}`.toLowerCase(), so a
-- name may not repeat within a type (case-insensitively) for one org.
CREATE UNIQUE INDEX IF NOT EXISTS uq_custom_fields_org_type_name
    ON custom_fields (org_id, type, lower(name)) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS ix_custom_fields_org_type
    ON custom_fields (org_id, type) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS custom_field_mappings (
    id                       TEXT                      NOT NULL DEFAULT gen_random_uuid(),
    org_id                   TEXT                      NOT NULL,
    entity                   custom_field_entity       NOT NULL,
    type                     custom_field_mapping_type NOT NULL DEFAULT 'FIELD',
    custom_field_id          TEXT                      NOT NULL REFERENCES custom_fields (id),
    -- Denormalised snapshot of the referenced custom field (legacy embedded
    -- `customField: RefCustomField`). Kept in sync by UpdateCustomField.
    custom_field_name        TEXT                      NOT NULL,
    custom_field_type        custom_field_type         NOT NULL,
    custom_field_extra_data  JSONB,
    display_name             TEXT                      NOT NULL,
    display_on_web           BOOLEAN                   NOT NULL DEFAULT FALSE,
    display_on_mobile        BOOLEAN                   NOT NULL DEFAULT FALSE,
    is_allow_mobile_modified BOOLEAN                   NOT NULL DEFAULT FALSE,
    is_display_on_document   BOOLEAN                   NOT NULL DEFAULT FALSE,
    required                 BOOLEAN                   NOT NULL DEFAULT FALSE,
    -- Per-(org, entity, type) singly-linked list giving the display order:
    -- exactly one row has is_head, and `next` points at the following row's id
    -- (NULL on the tail). Deliberately NOT a self-FK and NOT uniquely indexed
    -- on is_head — a reorder rewrites several rows inside one transaction and
    -- passes through transient states with two heads.
    is_head                  BOOLEAN                   NOT NULL DEFAULT FALSE,
    next                     TEXT,
    created_at               TIMESTAMPTZ               NOT NULL DEFAULT NOW(),
    updated_at               TIMESTAMPTZ               NOT NULL DEFAULT NOW(),
    created_by_id            TEXT,
    updated_by_id            TEXT,
    deleted_at               TIMESTAMPTZ,
    version                  INT                       NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

-- Legacy identity was `${entity}_${customFieldId}`.toLowerCase(); WMS
-- additionally keyed the duplicate check by mapping type.
CREATE UNIQUE INDEX IF NOT EXISTS uq_custom_field_mappings_org_entity_type_field
    ON custom_field_mappings (org_id, entity, type, custom_field_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS ix_custom_field_mappings_org_entity_type
    ON custom_field_mappings (org_id, entity, type) WHERE deleted_at IS NULL;
-- Supports the "who points at me" neighbour lookup the reorder/delete paths do.
CREATE INDEX IF NOT EXISTS ix_custom_field_mappings_next
    ON custom_field_mappings (org_id, entity, type, next) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS ix_custom_field_mappings_custom_field
    ON custom_field_mappings (org_id, custom_field_id) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS custom_field_mappings;
DROP TABLE IF EXISTS custom_fields;
DROP TYPE IF EXISTS custom_field_entity;
DROP TYPE IF EXISTS custom_field_mapping_type;
DROP TYPE IF EXISTS custom_field_type;
