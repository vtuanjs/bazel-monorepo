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

-- name: GetOrgMemberByIDOnly :one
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
  AND deleted_at IS NULL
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

-- name: UpdateOrgMember :one
-- Optimistic-lock compare-and-swap: only updates when the caller's expected
-- version still matches. A version mismatch updates zero rows (raw ErrNoRows),
-- which the repo translates into a conflict error to retry.
UPDATE org_members
SET role_id         = $2,
    disabled        = $3,
    job_title       = $4,
    is_main_contact = $5,
    updated_at      = now(),
    updated_by_id   = $6,
    deleted_at      = $7,
    version         = version + 1
WHERE id = $1
  AND version = $8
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
