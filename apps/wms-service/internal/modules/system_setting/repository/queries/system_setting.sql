-- name: GetSystemSettingByID :one
SELECT * FROM system_settings
WHERE id = @id AND org_id = @org_id AND deleted_at IS NULL;

-- GetSystemSettingByType is the lookup the carrier adapters and the save path
-- use: a carrier token is addressed by its type, never by id.
-- name: GetSystemSettingByType :one
SELECT * FROM system_settings
WHERE org_id = @org_id AND setting_type = @setting_type AND deleted_at IS NULL;

-- name: InsertSystemSetting :one
INSERT INTO system_settings (id, org_id, setting_type, access_token, created_by_id, updated_by_id)
VALUES (@id, @org_id, @setting_type, @access_token, @created_by_id, @updated_by_id)
RETURNING *;

-- name: UpdateSystemSetting :one
UPDATE system_settings
SET access_token  = @access_token,
    updated_by_id = @updated_by_id,
    updated_at    = @updated_at,
    version       = @new_version
WHERE id = @id AND org_id = @org_id AND version = @version AND deleted_at IS NULL
RETURNING *;
