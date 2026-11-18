-- name: GetCustomFieldMappingByID :one
SELECT * FROM custom_field_mappings WHERE id = @id AND org_id = @org_id AND deleted_at IS NULL;

-- name: InsertCustomFieldMapping :one
INSERT INTO custom_field_mappings (
    id, org_id, entity, type, custom_field_id,
    custom_field_name, custom_field_type, custom_field_extra_data,
    display_name, display_on_web, display_on_mobile,
    is_allow_mobile_modified, is_display_on_document, required,
    is_head, next, created_by_id, updated_by_id
) VALUES (
    @id, @org_id, @entity, @type, @custom_field_id,
    @custom_field_name, @custom_field_type, @custom_field_extra_data,
    @display_name, @display_on_web, @display_on_mobile,
    @is_allow_mobile_modified, @is_display_on_document, @required,
    @is_head, @next, @created_by_id, @updated_by_id
)
RETURNING *;

-- UpdateCustomFieldMapping is the version-guarded CAS. It rewrites every
-- mutable column — display rules, the denormalised custom-field snapshot and
-- the is_head/next list pointers — so one query serves the update, the reorder
-- and the soft-delete paths (`deleted_at` travels in as a param).
-- name: UpdateCustomFieldMapping :one
UPDATE custom_field_mappings
SET custom_field_name = @custom_field_name,
    custom_field_type = @custom_field_type,
    custom_field_extra_data = @custom_field_extra_data,
    display_name = @display_name,
    display_on_web = @display_on_web,
    display_on_mobile = @display_on_mobile,
    is_allow_mobile_modified = @is_allow_mobile_modified,
    is_display_on_document = @is_display_on_document,
    required = @required,
    is_head = @is_head,
    next = @next,
    deleted_at = @deleted_at,
    updated_by_id = @updated_by_id,
    updated_at = @updated_at,
    version = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version
RETURNING *;

-- AllCustomFieldMappings returns one entity's mappings. The rows come back in
-- creation order; the usecase re-orders them by walking the is_head/next list.
-- name: AllCustomFieldMappings :many
SELECT * FROM custom_field_mappings
WHERE org_id = @org_id AND entity = @entity AND deleted_at IS NULL
  AND type = @type -- :if @type
  AND display_name ILIKE '%' || @search || '%' -- :if @search
  AND display_on_mobile = TRUE -- :if @mobile_only
ORDER BY created_at ASC;

-- FindCustomFieldMappingByNext returns the row that points at @next — the
-- predecessor of a node. Used by the reorder and delete paths to re-link the
-- list. Scoped to (org, entity, type) because each combination owns its own list.
-- name: FindCustomFieldMappingByNext :one
SELECT * FROM custom_field_mappings
WHERE org_id = @org_id AND entity = @entity AND type = @type
  AND next = @next AND deleted_at IS NULL;

-- FindCustomFieldMappingTail returns the list's last node (the one with no
-- `next`), excluding @exclude_id so a node being moved never finds itself.
-- name: FindCustomFieldMappingTail :one
SELECT * FROM custom_field_mappings
WHERE org_id = @org_id AND entity = @entity AND type = @type
  AND next IS NULL AND id <> @exclude_id AND deleted_at IS NULL;

-- ListCustomFieldMappingsByCustomField backs the cascade from the custom-field
-- write path: renaming/reconfiguring a field refreshes every snapshot, deleting
-- one deletes every mapping that referenced it.
-- name: ListCustomFieldMappingsByCustomField :many
SELECT * FROM custom_field_mappings
WHERE org_id = @org_id AND custom_field_id = @custom_field_id AND deleted_at IS NULL
ORDER BY created_at ASC;

-- SyncCustomFieldSnapshot refreshes the denormalised copy of a custom field on
-- every mapping that references it. Replaces the legacy
-- CUSTOM_FIELD_MAPPING_UPDATE broker round-trip with a local statement.
-- name: SyncCustomFieldSnapshot :exec
UPDATE custom_field_mappings
SET custom_field_name = @custom_field_name,
    custom_field_type = @custom_field_type,
    custom_field_extra_data = @custom_field_extra_data,
    updated_by_id = @updated_by_id,
    updated_at = NOW(),
    version = version + 1
WHERE org_id = @org_id AND custom_field_id = @custom_field_id AND deleted_at IS NULL;
