-- name: InsertUser :exec
INSERT INTO users (
    id, email, password, is_internal, name, salutation, first_name, last_name,
    change_pass_required, activated, locked, ref_id, ref_description, created_by_id
) VALUES (
    @id, @email, @password, @is_internal, @name, @salutation, @first_name, @last_name,
    @change_pass_required, @activated, @locked, @ref_id, @ref_description, @created_by_id
);

-- name: GetUserByID :one
SELECT id, email, password, is_internal, name, salutation, first_name, last_name, avatar_url,
       last_login, change_pass_required, locked, activated, ref_id, ref_description,
       created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM users
WHERE id = @id AND deleted_at IS NULL
LIMIT 1;

-- name: GetUserByEmail :one
SELECT id, email, password, is_internal, name, salutation, first_name, last_name, avatar_url,
       last_login, change_pass_required, locked, activated, ref_id, ref_description,
       created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM users
WHERE email = @email AND deleted_at IS NULL
LIMIT 1;

-- name: UpdateUser :exec
UPDATE users
SET name = @name, salutation = @salutation, first_name = @first_name, last_name = @last_name,
    avatar_url = @avatar_url, change_pass_required = @change_pass_required, locked = @locked, activated = @activated,
    password = @password, updated_at = @updated_at, version = version + 1, updated_by_id = @updated_by_id
WHERE id = @id AND deleted_at IS NULL;

-- name: DeleteUser :exec
UPDATE users SET deleted_at = now(), version = version + 1 WHERE id = @id AND deleted_at IS NULL;

-- name: ListUsers :many
SELECT id, email, password, is_internal, name, salutation, first_name, last_name, avatar_url,
       last_login, change_pass_required, locked, activated, ref_id, ref_description,
       created_at, updated_at, deleted_at, version, created_by_id, updated_by_id
FROM users
WHERE
    1 = 1
    AND deleted_at IS NULL
    AND is_internal = @is_internal -- :if @is_internal
    AND activated = @activated -- :if @activated
    AND locked = @locked -- :if @locked
ORDER BY created_at DESC
LIMIT @lmt OFFSET @off;

-- name: CountUsers :one
SELECT COUNT(*)
FROM users
WHERE
    1 = 1
    AND deleted_at IS NULL
    AND is_internal = @is_internal -- :if @is_internal
    AND activated = @activated -- :if @activated
    AND locked = @locked -- :if @locked
    AND TRUE;
