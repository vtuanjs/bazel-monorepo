-- name: InsertOrganization :exec
INSERT INTO organizations (id, name, slug, parent_id, owner_id, status, metadata)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetOrganizationByID :one
SELECT id, name, slug, parent_id, owner_id, status, metadata, created_at, updated_at
FROM organizations
WHERE id = $1
LIMIT 1;

-- name: GetOrganizationBySlug :one
SELECT id, name, slug, parent_id, owner_id, status, metadata, created_at, updated_at
FROM organizations
WHERE slug = $1
LIMIT 1;

-- name: ExistsOrganizationBySlug :one
SELECT EXISTS(SELECT 1 FROM organizations WHERE slug = $1);

-- name: UpdateOrganization :exec
UPDATE organizations
SET name = $2, slug = $3, status = $4, metadata = $5, updated_at = $6
WHERE id = $1;

-- name: DeleteOrganization :exec
DELETE FROM organizations WHERE id = $1;

-- name: ListOrganizations :many
SELECT id, name, slug, parent_id, owner_id, status, metadata, created_at, updated_at
FROM organizations
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListOrganizationsByOwnerID :many
SELECT id, name, slug, parent_id, owner_id, status, metadata, created_at, updated_at
FROM organizations
WHERE owner_id = $1
ORDER BY created_at DESC;

-- name: CountOrganizations :one
SELECT COUNT(*) FROM organizations;

-- name: InsertOrganizationMember :exec
INSERT INTO organization_members (id, organization_id, user_id, role_id, status, joined_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: GetOrganizationMemberByID :one
SELECT id, organization_id, user_id, role_id, status, joined_at, created_at, updated_at
FROM organization_members
WHERE id = $1
LIMIT 1;

-- name: GetOrganizationMemberByUserAndOrg :one
SELECT id, organization_id, user_id, role_id, status, joined_at, created_at, updated_at
FROM organization_members
WHERE user_id = $1 AND organization_id = $2
LIMIT 1;

-- name: UpdateOrganizationMember :exec
UPDATE organization_members
SET role_id = $2, status = $3, updated_at = $4
WHERE id = $1;

-- name: DeleteOrganizationMember :exec
DELETE FROM organization_members WHERE id = $1;

-- name: ListOrganizationMembers :many
SELECT id, organization_id, user_id, role_id, status, joined_at, created_at, updated_at
FROM organization_members
WHERE organization_id = $1
ORDER BY joined_at ASC;

-- name: InsertOrganizationInvitation :exec
INSERT INTO organization_invitations (id, organization_id, email, role_id, invited_by, token, status, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: GetOrganizationInvitationByID :one
SELECT id, organization_id, email, role_id, invited_by, token, status, expires_at, created_at, updated_at
FROM organization_invitations
WHERE id = $1
LIMIT 1;

-- name: GetOrganizationInvitationByToken :one
SELECT id, organization_id, email, role_id, invited_by, token, status, expires_at, created_at, updated_at
FROM organization_invitations
WHERE token = $1
LIMIT 1;

-- name: GetOrganizationInvitationByEmailAndOrg :one
SELECT id, organization_id, email, role_id, invited_by, token, status, expires_at, created_at, updated_at
FROM organization_invitations
WHERE email = $1 AND organization_id = $2
LIMIT 1;

-- name: UpdateOrganizationInvitation :exec
UPDATE organization_invitations
SET status = $2, updated_at = $3
WHERE id = $1;

-- name: ListOrganizationInvitations :many
SELECT id, organization_id, email, role_id, invited_by, token, status, expires_at, created_at, updated_at
FROM organization_invitations
WHERE organization_id = $1
ORDER BY created_at DESC;
