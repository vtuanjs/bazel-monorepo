-- name: GetOrgMemberByUserAndOrg :one
SELECT
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    org_id,
    user_id,
    role_id,
    disabled,
    job_title,
    is_main_contact
FROM org_members
WHERE user_id = $1
  AND org_id = $2
  AND deleted_at IS NULL
LIMIT 1;

-- name: GetOrgMemberByID :one
SELECT
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    org_id,
    user_id,
    role_id,
    disabled,
    job_title,
    is_main_contact
FROM org_members
WHERE id = $1
  AND org_id = $2
  AND deleted_at IS NULL
LIMIT 1;

-- name: GetOrgMemberByIDForCmd :one
SELECT
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    org_id,
    user_id,
    role_id,
    disabled,
    job_title,
    is_main_contact
FROM org_members
WHERE id = $1
LIMIT 1;

-- name: SaveOrgMember :one
INSERT INTO org_members (id, org_id, user_id, role_id, disabled, job_title, is_main_contact, created_by_id, updated_by_id, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (id) DO UPDATE
SET role_id         = EXCLUDED.role_id,
    job_title       = EXCLUDED.job_title,
    is_main_contact = EXCLUDED.is_main_contact,
    disabled        = EXCLUDED.disabled,
    updated_at      = now(),
    updated_by_id   = EXCLUDED.updated_by_id,
    version         = org_members.version + 1,
    deleted_at      = EXCLUDED.deleted_at
RETURNING
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    org_id,
    user_id,
    role_id,
    disabled,
    job_title,
    is_main_contact;

-- name: ListOrgMembers :many
SELECT
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    org_id,
    user_id,
    role_id,
    disabled,
    job_title,
    is_main_contact
FROM org_members
WHERE org_id = $1
  AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountOrgMembers :one
SELECT COUNT(*) FROM org_members WHERE org_id = $1 AND deleted_at IS NULL;
