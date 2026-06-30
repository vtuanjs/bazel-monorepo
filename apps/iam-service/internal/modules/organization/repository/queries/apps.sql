-- name: ListApps :many
SELECT id, description
FROM apps
WHERE deleted_at IS NULL
ORDER BY id;
