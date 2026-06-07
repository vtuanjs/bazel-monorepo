-- +goose Up

ALTER TABLE users
  ADD COLUMN IF NOT EXISTS is_internal BOOLEAN NOT NULL DEFAULT FALSE,
  ADD COLUMN IF NOT EXISTS name TEXT,
  ADD COLUMN IF NOT EXISTS salutation TEXT,
  ADD COLUMN IF NOT EXISTS avatar_url TEXT,
  ADD COLUMN IF NOT EXISTS last_login TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS change_pass_required BOOLEAN NOT NULL DEFAULT TRUE,
  ADD COLUMN IF NOT EXISTS locked BOOLEAN NOT NULL DEFAULT FALSE,
  ADD COLUMN IF NOT EXISTS activated BOOLEAN NOT NULL DEFAULT FALSE,
  ADD COLUMN IF NOT EXISTS ref_id TEXT,
  ADD COLUMN IF NOT EXISTS ref_description TEXT,
  ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS version INT NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS created_by_id TEXT,
  ADD COLUMN IF NOT EXISTS updated_by_id TEXT;

-- Backfill name from first_name + last_name for existing rows
UPDATE users SET name = TRIM(first_name || ' ' || last_name) WHERE name IS NULL;

-- Backfill activated: existing ACTIVE users are activated
UPDATE users SET activated = (status IN ('ACTIVE', 'active', 'ACTIVATED'));

-- Backfill locked: existing SUSPENDED users are locked
UPDATE users SET locked = (status = 'SUSPENDED');

-- +goose Down

ALTER TABLE users
  DROP COLUMN IF EXISTS is_internal,
  DROP COLUMN IF EXISTS name,
  DROP COLUMN IF EXISTS salutation,
  DROP COLUMN IF EXISTS avatar_url,
  DROP COLUMN IF EXISTS last_login,
  DROP COLUMN IF EXISTS change_pass_required,
  DROP COLUMN IF EXISTS locked,
  DROP COLUMN IF EXISTS activated,
  DROP COLUMN IF EXISTS ref_id,
  DROP COLUMN IF EXISTS ref_description,
  DROP COLUMN IF EXISTS deleted_at,
  DROP COLUMN IF EXISTS version,
  DROP COLUMN IF EXISTS created_by_id,
  DROP COLUMN IF EXISTS updated_by_id;
