-- name: InsertOrgMemberRole :exec
INSERT INTO org_member_roles (id, org_member_id, role_id, created_by_id, updated_by_id)
VALUES ($1, $2, $3, $4, $5);

-- name: SoftDeleteOrgMemberRolesByMember :exec
UPDATE org_member_roles
SET deleted_at    = now(),
    updated_at    = now(),
    updated_by_id = $2,
    version       = version + 1
WHERE org_member_id = $1
  AND deleted_at IS NULL;

-- name: ListRoleIDsByMember :many
SELECT role_id
FROM org_member_roles
WHERE org_member_id = $1
  AND deleted_at IS NULL
ORDER BY role_id;

-- name: ListRoleNamesByMember :many
SELECT r.name
FROM org_member_roles omr
JOIN roles r ON r.id = omr.role_id AND r.deleted_at IS NULL
WHERE omr.org_member_id = $1
  AND omr.deleted_at IS NULL
ORDER BY r.name;
