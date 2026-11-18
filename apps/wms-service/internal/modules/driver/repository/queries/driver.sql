-- name: GetDriverByID :one
SELECT * FROM drivers
WHERE id = @id AND org_id = @org_id AND deleted_at IS NULL;

-- GetDriverByUserID backs the Mobile* RPCs: a driver using the mobile app is
-- identified by the authenticated IAM user id, never by a path parameter.
-- name: GetDriverByUserID :one
SELECT * FROM drivers
WHERE user_id = @user_id AND org_id = @org_id AND deleted_at IS NULL;

-- name: InsertDriver :one
INSERT INTO drivers (
    id, org_id, code, user_id,
    name, phone, email,
    id_card_no, id_card_issued_date, id_card_issued_place, address, avatar,
    license_no, license_expiry_date, license_type,
    emergency_contact_phone,
    bank_name, bank_account_number, bank_account_name, bank_branch_name,
    status, created_by_id, updated_by_id
)
VALUES (
    @id, @org_id, @code, @user_id,
    @name, @phone, @email,
    @id_card_no, @id_card_issued_date, @id_card_issued_place, @address, @avatar,
    @license_no, @license_expiry_date, @license_type,
    @emergency_contact_phone,
    @bank_name, @bank_account_number, @bank_account_name, @bank_branch_name,
    @status, @created_by_id, @updated_by_id
)
RETURNING *;

-- name: UpdateDriver :one
UPDATE drivers
SET name                    = @name,
    email                   = @email,
    id_card_no              = @id_card_no,
    id_card_issued_date     = @id_card_issued_date,
    id_card_issued_place    = @id_card_issued_place,
    address                 = @address,
    avatar                  = @avatar,
    license_no              = @license_no,
    license_expiry_date     = @license_expiry_date,
    license_type            = @license_type,
    emergency_contact_phone = @emergency_contact_phone,
    bank_name               = @bank_name,
    bank_account_number     = @bank_account_number,
    bank_account_name       = @bank_account_name,
    bank_branch_name        = @bank_branch_name,
    status                  = @status,
    updated_by_id           = @updated_by_id,
    updated_at              = @updated_at,
    version                 = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version AND deleted_at IS NULL
RETURNING *;

-- DeleteDriver is the soft-delete arm of the same version-guarded CAS. The
-- unique indexes are partial (WHERE deleted_at IS NULL), so deleting frees the
-- driver's phone, e-mail and citizen id for reuse — the legacy delete had to
-- null out `general.phone` by hand to get the same effect.
-- name: DeleteDriver :one
UPDATE drivers
SET deleted_at    = @deleted_at,
    updated_by_id = @updated_by_id,
    updated_at    = @updated_at,
    version       = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version AND deleted_at IS NULL
RETURNING *;

-- name: ListDrivers :many
SELECT * FROM drivers
WHERE org_id = @org_id AND deleted_at IS NULL
  AND license_type = @license_type -- :if @license_type
  AND license_type = ANY(@license_types::driver_license_type[]) -- :if @license_types
  AND status = @status -- :if @status
  AND status = ANY(@statuses::driver_status[]) -- :if @statuses
  AND bank_name = @bank_name -- :if @bank_name
  AND NOT (id = ANY(@ignore_ids::text[])) -- :if @ignore_ids
  AND license_expiry_date >= @license_expiry_from -- :if @license_expiry_from
  AND license_expiry_date <= @license_expiry_to -- :if @license_expiry_to
  AND created_at >= @created_from -- :if @created_from
  AND created_at <= @created_to -- :if @created_to
  AND ( -- :if @search
        code ILIKE '%' || @search || '%'
     OR name ILIKE '%' || @search || '%'
     OR phone ILIKE '%' || @search || '%'
     OR email ILIKE '%' || @search || '%'
     OR id_card_no ILIKE '%' || @search || '%'
  )
ORDER BY created_at DESC, id DESC
LIMIT @lmt OFFSET @off;

-- CountDrivers mirrors ListDrivers' filters exactly so the page total matches.
-- name: CountDrivers :one
SELECT COUNT(*) FROM drivers
WHERE org_id = @org_id AND deleted_at IS NULL
  AND license_type = @license_type -- :if @license_type
  AND license_type = ANY(@license_types::driver_license_type[]) -- :if @license_types
  AND status = @status -- :if @status
  AND status = ANY(@statuses::driver_status[]) -- :if @statuses
  AND bank_name = @bank_name -- :if @bank_name
  AND NOT (id = ANY(@ignore_ids::text[])) -- :if @ignore_ids
  AND license_expiry_date >= @license_expiry_from -- :if @license_expiry_from
  AND license_expiry_date <= @license_expiry_to -- :if @license_expiry_to
  AND created_at >= @created_from -- :if @created_from
  AND created_at <= @created_to -- :if @created_to
  AND ( -- :if @search
        code ILIKE '%' || @search || '%'
     OR name ILIKE '%' || @search || '%'
     OR phone ILIKE '%' || @search || '%'
     OR email ILIKE '%' || @search || '%'
     OR id_card_no ILIKE '%' || @search || '%'
  )
;

-- ExportDrivers is the unpaged variant of ListDrivers, feeding the export
-- spreadsheet. Same filters, no LIMIT/OFFSET.
-- name: ExportDrivers :many
SELECT * FROM drivers
WHERE org_id = @org_id AND deleted_at IS NULL
  AND license_type = @license_type -- :if @license_type
  AND license_type = ANY(@license_types::driver_license_type[]) -- :if @license_types
  AND status = @status -- :if @status
  AND status = ANY(@statuses::driver_status[]) -- :if @statuses
  AND bank_name = @bank_name -- :if @bank_name
  AND NOT (id = ANY(@ignore_ids::text[])) -- :if @ignore_ids
  AND license_expiry_date >= @license_expiry_from -- :if @license_expiry_from
  AND license_expiry_date <= @license_expiry_to -- :if @license_expiry_to
  AND created_at >= @created_from -- :if @created_from
  AND created_at <= @created_to -- :if @created_to
  AND ( -- :if @search
        code ILIKE '%' || @search || '%'
     OR name ILIKE '%' || @search || '%'
     OR phone ILIKE '%' || @search || '%'
     OR email ILIKE '%' || @search || '%'
     OR id_card_no ILIKE '%' || @search || '%'
  )
ORDER BY created_at DESC, id DESC;
