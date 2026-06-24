-- name: GetOrgByID :one
SELECT id, name, code, logo_url
FROM organizations
WHERE id = $1 AND deleted_at IS NULL;
