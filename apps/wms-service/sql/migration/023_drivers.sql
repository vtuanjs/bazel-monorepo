-- +goose Up
-- drivers is TMS-only master data (legacy `tms-service` `drivers` collection).
-- No OMS/WMS counterpart exists, so the module keeps its bare name — see
-- 06-oms-tms-merge-plan.md §3.2 (only colliding names get an oms_/tms_ prefix).
--
-- Enum values are the legacy strings verbatim (EDriverStatus,
-- EDriverLicenseType, EBankName) so migrated data and existing clients keep
-- working.

CREATE TYPE driver_status AS ENUM ('ACTIVATED', 'DEACTIVATE');

CREATE TYPE driver_license_type AS ENUM ('B1', 'B2', 'C', 'D', 'E', 'F', 'FB2', 'FC', 'FE');

CREATE TYPE driver_bank_name AS ENUM (
    'ABBANK', 'ACB', 'AGRIBANK', 'ANZVL', 'BAC_A_BANK', 'BAOVIET_BANK', 'BIDV',
    'CB', 'CIMB', 'CO_OP_BANK', 'DONG_A_BANK', 'EXIMBANK', 'GP_BANK', 'HD_BANK',
    'HLBVN', 'HSBC', 'IVB', 'KIENLONGBANK', 'LIEN_VIET_POST_BANK', 'MBBANK',
    'MSB', 'NAM_A_BANK', 'NCB', 'OCB', 'OCEAN_BANK', 'P_VCOM_BANK', 'PBVN',
    'PG_BANK', 'SACOMBANK', 'SAIGONBANK', 'SCB', 'SCBVL', 'SE_A_BANK', 'SHB',
    'SHBVN', 'TECHCOMBANK', 'TP_BANK', 'UOB', 'VBSP', 'VDB', 'VIB',
    'VIET_A_BANK', 'VIET_CAPITAL_BANK', 'VIETBANK', 'VIETCOMBANK', 'VIETIN_BANK',
    'VP_BANK', 'VRB', 'WOORI'
);

CREATE TABLE IF NOT EXISTS drivers (
    id                      TEXT                NOT NULL DEFAULT gen_random_uuid(),
    org_id                  TEXT                NOT NULL,
    -- Business code, minted from the counter module (legacy field name: `no`).
    code                    TEXT                NOT NULL,
    -- IAM user backing this driver. Legacy made the Mongo _id equal to the
    -- invited project member's userId; here the aggregate keeps its own id and
    -- points at the user, which is what the Mobile* RPCs resolve the caller by.
    user_id                 TEXT,

    -- general.* — flattened because every leaf is searched, filtered or
    -- uniqueness-checked; only the nested BaseAddress stays a JSONB document.
    name                    TEXT                NOT NULL,
    phone                   TEXT                NOT NULL,
    email                   TEXT                NOT NULL,
    id_card_no              TEXT                NOT NULL,
    id_card_issued_date     TIMESTAMPTZ         NOT NULL,
    id_card_issued_place    TEXT                NOT NULL,
    address                 JSONB,
    avatar                  JSONB,

    -- license.*
    license_no              TEXT                NOT NULL,
    license_expiry_date     TIMESTAMPTZ         NOT NULL,
    license_type            driver_license_type,

    -- emergenctyContact.* — the only persisted leaf is the phone number.
    emergency_contact_phone TEXT,

    -- bankingInfo.* — four flat scalars, one of which (bank_name) is a list
    -- filter, so they are columns rather than a JSONB blob.
    bank_name               driver_bank_name,
    bank_account_number     TEXT,
    bank_account_name       TEXT,
    bank_branch_name        TEXT,

    status                  driver_status       NOT NULL DEFAULT 'ACTIVATED',

    created_at              TIMESTAMPTZ         NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ         NOT NULL DEFAULT NOW(),
    created_by_id           TEXT,
    updated_by_id           TEXT,
    deleted_at              TIMESTAMPTZ,
    version                 INT                 NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_drivers_org_code
    ON drivers(org_id, code) WHERE deleted_at IS NULL;

-- Legacy enforced a unique sparse index on general.phone and checked email and
-- idCard.no in application code (buggily — one findOne($or) compared three
-- fields against a single arbitrary match). All three are constraints here.
CREATE UNIQUE INDEX IF NOT EXISTS uq_drivers_org_phone
    ON drivers(org_id, phone) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_drivers_org_email
    ON drivers(org_id, email) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_drivers_org_id_card_no
    ON drivers(org_id, id_card_no) WHERE deleted_at IS NULL;

-- One driver record per IAM user; the Mobile* RPCs look the caller up by it.
CREATE UNIQUE INDEX IF NOT EXISTS uq_drivers_org_user
    ON drivers(org_id, user_id) WHERE deleted_at IS NULL AND user_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS ix_drivers_org_status
    ON drivers(org_id, status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS ix_drivers_org_license_expiry
    ON drivers(org_id, license_expiry_date) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS drivers;
DROP TYPE IF EXISTS driver_bank_name;
DROP TYPE IF EXISTS driver_license_type;
DROP TYPE IF EXISTS driver_status;
