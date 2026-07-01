-- name: SaveUser :one
INSERT INTO users (id, email, password, role, name, salutation, first_name, last_name,
                   avatar_url, last_login, change_pass_required, locked, activated,
                   ref_id, ref_description, created_by_id, updated_by_id, deleted_at)
VALUES (@id, @email, @password, @role, @name, @salutation, @first_name, @last_name,
        @avatar_url, @last_login, @change_pass_required, @locked, @activated,
        @ref_id, @ref_description, @created_by_id, @updated_by_id, @deleted_at)
ON CONFLICT (id) DO UPDATE
SET email                = EXCLUDED.email,
    password             = EXCLUDED.password,
    role                 = EXCLUDED.role,
    name                 = EXCLUDED.name,
    salutation           = EXCLUDED.salutation,
    first_name           = EXCLUDED.first_name,
    last_name            = EXCLUDED.last_name,
    avatar_url           = EXCLUDED.avatar_url,
    last_login           = EXCLUDED.last_login,
    change_pass_required = EXCLUDED.change_pass_required,
    locked               = EXCLUDED.locked,
    activated            = EXCLUDED.activated,
    ref_id               = EXCLUDED.ref_id,
    ref_description      = EXCLUDED.ref_description,
    updated_at           = now(),
    updated_by_id        = EXCLUDED.updated_by_id,
    version              = users.version + 1,
    deleted_at           = EXCLUDED.deleted_at
RETURNING id, email, password, role, name, salutation, first_name, last_name, avatar_url,
          last_login, change_pass_required, locked, activated, ref_id, ref_description,
          created_at, updated_at, deleted_at, version, created_by_id, updated_by_id;

-- name: UpdateUser :one
-- Optimistic-lock compare-and-swap: only updates when the caller's expected
-- version still matches. A version mismatch updates zero rows (UPDATE ...
-- RETURNING surfaces raw ErrNoRows), which the repo translates into a conflict
-- error to retry. No deleted_at IS NULL guard: version is the guard and the
-- soft-delete mutation travels through the deleted_at param.
UPDATE users
SET email                = @email,
    password             = @password,
    role                 = @role,
    name                 = @name,
    salutation           = @salutation,
    first_name           = @first_name,
    last_name            = @last_name,
    avatar_url           = @avatar_url,
    last_login           = @last_login,
    change_pass_required = @change_pass_required,
    locked               = @locked,
    activated            = @activated,
    ref_id               = @ref_id,
    ref_description      = @ref_description,
    deleted_at           = @deleted_at,
    updated_at           = now(),
    updated_by_id        = @updated_by_id,
    version              = version + 1
WHERE id = @id
  AND version = @version
RETURNING id, email, password, role, name, salutation, first_name, last_name, avatar_url,
          last_login, change_pass_required, locked, activated, ref_id, ref_description,
          created_at, updated_at, deleted_at, version, created_by_id, updated_by_id;

-- name: GetUserByID :one
SELECT id, email, password, role, name, salutation, first_name, last_name, avatar_url,
       last_login, change_pass_required, locked, activated, ref_id, ref_description,
       created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM users
WHERE id = @id AND deleted_at IS NULL
LIMIT 1;

-- name: GetUserByEmail :one
SELECT id, email, password, role, name, salutation, first_name, last_name, avatar_url,
       last_login, change_pass_required, locked, activated, ref_id, ref_description,
       created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM users
WHERE email = @email AND deleted_at IS NULL
LIMIT 1;

-- name: ListUsers :many
SELECT id, email, password, role, name, salutation, first_name, last_name, avatar_url,
       last_login, change_pass_required, locked, activated, ref_id, ref_description,
       created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM users
WHERE
    1 = 1
    AND deleted_at IS NULL
    AND role = @role -- :if @role
    AND activated = @activated -- :if @activated
    AND locked = @locked -- :if @locked
    AND (email ILIKE @search OR name ILIKE @search) -- :if @search
ORDER BY created_at DESC
LIMIT @lmt OFFSET @off;

-- name: CountUsers :one
SELECT COUNT(*)
FROM users
WHERE
    1 = 1
    AND deleted_at IS NULL
    AND role = @role -- :if @role
    AND activated = @activated -- :if @activated
    AND locked = @locked -- :if @locked
    AND (email ILIKE @search OR name ILIKE @search) -- :if @search
    AND TRUE;


-- name: BatchDeleteUser :batchexec
DELETE FROM users
WHERE id = $1;