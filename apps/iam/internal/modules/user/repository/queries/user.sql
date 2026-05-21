-- name: InsertUser :exec
INSERT INTO users (id, email, password, first_name, last_name, status)
VALUES (@id, @email, @password, @first_name, @last_name, @status);

-- name: GetUserByID :one
SELECT id, email, password, first_name, last_name, status, created_at, updated_at
FROM users
WHERE id = @id
LIMIT 1;

-- name: GetUserByEmail :one
SELECT id, email, password, first_name, last_name, status, created_at, updated_at
FROM users
WHERE email = @email
LIMIT 1;

-- name: UpdateUser :exec
UPDATE users
SET first_name = @first_name, last_name = @last_name, status = @status, updated_at = @updated_at
WHERE id = @id;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = @id;

-- name: ListUsers :many
SELECT id, email, password, first_name, last_name, status, created_at, updated_at
FROM users
WHERE
    1 = 1
    AND status = @status -- :if @status
ORDER BY created_at DESC
LIMIT @lmt OFFSET @off;

-- name: CountUsers :one
SELECT COUNT(*)
FROM users
WHERE
    1 = 1
    AND status = @status; -- :if @status
