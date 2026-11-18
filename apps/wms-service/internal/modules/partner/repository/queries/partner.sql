-- name: GetPartnerByID :one
SELECT * FROM partners WHERE id = @id AND org_id = @org_id AND deleted_at IS NULL;

-- name: InsertPartner :one
INSERT INTO partners (id, org_id, name, code, partner_type, phone, email, address, tax_code, remark, created_by_id, updated_by_id)
VALUES (@id, @org_id, @name, @code, @partner_type, @phone, @email, @address, @tax_code, @remark, @created_by_id, @updated_by_id)
RETURNING *;

-- name: UpdatePartner :one
UPDATE partners
SET name = @name, partner_type = @partner_type, phone = @phone, email = @email, address = @address,
    tax_code = @tax_code, remark = @remark, updated_by_id = @updated_by_id, updated_at = @updated_at,
    version = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version AND deleted_at IS NULL
RETURNING *;

-- name: DeletePartner :one
UPDATE partners
SET deleted_at = @deleted_at, updated_by_id = @updated_by_id, updated_at = @updated_at, version = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version AND deleted_at IS NULL
RETURNING *;

-- name: ListPartners :many
SELECT * FROM partners
WHERE org_id = @org_id AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT @lmt OFFSET @off;

-- name: CountPartners :one
SELECT COUNT(*) FROM partners WHERE org_id = @org_id AND deleted_at IS NULL;
