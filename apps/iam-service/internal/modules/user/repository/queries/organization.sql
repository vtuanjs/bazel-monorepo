-- name: GetOrgByID :one
SELECT id, name, code, logo_url
FROM organizations
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListOrgRolesByUserAndOrg :many
SELECT r.id, r.name, r."group"
FROM org_member_roles omr
JOIN org_members om ON om.id = omr.org_member_id AND om.deleted_at IS NULL
JOIN roles r ON r.id = omr.role_id AND r.deleted_at IS NULL
WHERE om.user_id = $1
  AND om.org_id = $2
  AND omr.deleted_at IS NULL
ORDER BY r.name;
