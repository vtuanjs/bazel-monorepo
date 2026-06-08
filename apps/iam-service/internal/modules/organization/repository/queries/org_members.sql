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

-- name: InsertOrgMember :one
INSERT INTO org_members (
    id, created_by_id, org_id, user_id, role_id, disabled, job_title, is_main_contact
) VALUES (
    uuid_generate_v7(), $1, $2, $3, $4, false, $5, $6
)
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

-- name: UpdateOrgMember :one
UPDATE org_members
SET
    role_id        = $3,
    job_title      = $4,
    is_main_contact = $5,
    updated_at     = now(),
    updated_by_id  = $6,
    version        = version + 1
WHERE id = $1
  AND org_id = $2
  AND deleted_at IS NULL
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

-- name: SoftDeleteOrgMember :one
UPDATE org_members
SET
    deleted_at    = now(),
    updated_at    = now(),
    updated_by_id = $3
WHERE id = $1
  AND org_id = $2
  AND deleted_at IS NULL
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

-- name: GetOrgMemberByIDForWrite :one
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
