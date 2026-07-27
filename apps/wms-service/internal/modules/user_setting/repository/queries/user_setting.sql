-- name: GetUserSetting :one
SELECT * FROM user_settings
WHERE org_id = @org_id AND user_id = @user_id AND deleted_at IS NULL;

-- SetUserSettingKey writes one key into the document and leaves the rest
-- alone, creating the row on first use. Doing it in a single statement (rather
-- than the legacy read-create-update round trip) makes concurrent writes to
-- *different* keys safe; concurrent writes to the *same* key are last-write-
-- wins, which is the legacy behaviour.
-- name: SetUserSettingKey :one
INSERT INTO user_settings (id, org_id, user_id, setting, created_by_id, updated_by_id)
VALUES (@id, @org_id, @user_id, jsonb_build_object(@key::text, @data::jsonb), @actor_id, @actor_id)
ON CONFLICT (org_id, user_id) DO UPDATE
SET setting       = user_settings.setting || jsonb_build_object(@key::text, @data::jsonb),
    updated_by_id = @actor_id,
    updated_at    = NOW(),
    version       = user_settings.version + 1
RETURNING *;
