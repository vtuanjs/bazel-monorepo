-- name: GetCustomFieldByID :one
SELECT * FROM custom_fields WHERE id = @id AND org_id = @org_id AND deleted_at IS NULL;

-- name: InsertCustomField :one
INSERT INTO custom_fields (id, org_id, name, type, extra_data, created_by_id, updated_by_id)
VALUES (@id, @org_id, @name, @type, @extra_data, @created_by_id, @updated_by_id)
RETURNING *;

-- UpdateCustomField is the version-guarded CAS covering both the update and the
-- soft-delete path (`deleted_at` travels in as a param).
-- name: UpdateCustomField :one
UPDATE custom_fields
SET extra_data = @extra_data,
    deleted_at = @deleted_at,
    updated_by_id = @updated_by_id,
    updated_at = @updated_at,
    version = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version
RETURNING *;

-- name: ListCustomFields :many
SELECT * FROM custom_fields
WHERE org_id = @org_id AND deleted_at IS NULL
  AND type = @type -- :if @type
  AND name ILIKE '%' || @search || '%' -- :if @search
ORDER BY created_at DESC
LIMIT @lmt OFFSET @off;

-- name: CountCustomFields :one
SELECT COUNT(*) FROM custom_fields
WHERE org_id = @org_id AND deleted_at IS NULL
  AND type = @type -- :if @type
  AND name ILIKE '%' || @search || '%' -- :if @search
;

-- AllCustomFields is the unpaged variant used to populate pickers.
-- name: AllCustomFields :many
SELECT * FROM custom_fields
WHERE org_id = @org_id AND deleted_at IS NULL
  AND type = @type -- :if @type
  AND name ILIKE '%' || @search || '%' -- :if @search
ORDER BY created_at DESC;

-- CountCustomFieldsByName backs the "is this name still free?" form check.
-- The comparison is case-insensitive because the legacy Mongo `_id` was
-- `${type}_${name}` lower-cased, so casing never distinguished two fields.
-- name: CountCustomFieldsByName :one
SELECT COUNT(*) FROM custom_fields
WHERE org_id = @org_id AND type = @type AND lower(name) = lower(@name) AND deleted_at IS NULL;

-- AllUnmappedCustomFields lists the definitions not yet attached to `entity`.
--
-- Signature fields live in their own world: a SIGNATURE mapping may only carry
-- a SIGNATURE field and vice versa, so exactly one of the two flags is set by
-- the caller (legacy CustomFieldService.getAllUnmapped).
--
-- The NOT EXISTS matches the legacy filter, which keys on `entity` alone and
-- ignores the mapping type.
-- name: AllUnmappedCustomFields :many
SELECT cf.* FROM custom_fields cf
WHERE cf.org_id = @org_id AND cf.deleted_at IS NULL
  AND cf.type = 'SIGNATURE' -- :if @signature_only
  AND cf.type <> 'SIGNATURE' -- :if @exclude_signature
  AND NOT EXISTS (
    SELECT 1 FROM custom_field_mappings m
    WHERE m.org_id = cf.org_id
      AND m.custom_field_id = cf.id
      AND m.entity = @entity
      AND m.deleted_at IS NULL
  )
ORDER BY cf.created_at DESC;
