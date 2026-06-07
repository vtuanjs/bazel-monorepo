-- name: InsertOrganization :one
INSERT INTO organizations (
    id, created_by_id, app, name, logo_url, locked, metadata, address, owner_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    app,
    name,
    logo_url,
    locked,
    metadata,
    address,
    owner_id;

-- name: GetOrganizationByID :one
SELECT
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    app,
    name,
    logo_url,
    locked,
    metadata,
    address,
    owner_id
FROM organizations
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: UpdateOrganization :one
UPDATE organizations
SET
    name         = $2,
    logo_url     = $3,
    address      = $4,
    metadata     = $5,
    updated_at   = now(),
    updated_by_id = $6,
    version      = version + 1
WHERE id = $1
  AND deleted_at IS NULL
RETURNING
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    app,
    name,
    logo_url,
    locked,
    metadata,
    address,
    owner_id;

-- name: SoftDeleteOrganization :one
UPDATE organizations
SET
    deleted_at    = now(),
    updated_at    = now(),
    updated_by_id = $2
WHERE id = $1
  AND deleted_at IS NULL
RETURNING
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    app,
    name,
    logo_url,
    locked,
    metadata,
    address,
    owner_id;

-- name: ListOrganizations :many
SELECT
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    app,
    name,
    logo_url,
    locked,
    metadata,
    address,
    owner_id
FROM organizations
WHERE deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountOrganizations :one
SELECT COUNT(*) FROM organizations WHERE deleted_at IS NULL;

-- name: InsertOrgRole :one
INSERT INTO org_roles (
    id, created_by_id, name, is_system, org_id, description
) VALUES (
    uuid_generate_v7(), $1, $2, false, $3, $4
)
RETURNING
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    name,
    is_system,
    org_id,
    description;

-- name: GetOrgRoleByID :one
SELECT
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    name,
    is_system,
    org_id,
    description
FROM org_roles
WHERE id = $1
  AND org_id = $2
  AND deleted_at IS NULL
LIMIT 1;

-- name: UpdateOrgRole :one
UPDATE org_roles
SET
    name          = $3,
    description   = $4,
    updated_at    = now(),
    updated_by_id = $5,
    version       = version + 1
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
    name,
    is_system,
    org_id,
    description;

-- name: SoftDeleteOrgRole :one
UPDATE org_roles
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
    name,
    is_system,
    org_id,
    description;

-- name: ListOrgRoles :many
SELECT
    id,
    created_at,
    updated_at,
    deleted_at,
    version,
    created_by_id,
    updated_by_id,
    name,
    is_system,
    org_id,
    description
FROM org_roles
WHERE org_id = $1
  AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountOrgRoles :one
SELECT COUNT(*) FROM org_roles WHERE org_id = $1 AND deleted_at IS NULL;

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
