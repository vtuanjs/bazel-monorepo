-- name: InsertUserCode :exec
INSERT INTO user_codes (id, user_id, code, kind, expires_at, created_at)
VALUES (@id, @user_id, @code, @kind, @expires_at, now());

-- name: FindUserCode :one
SELECT id, user_id, code, kind, expires_at, used_at, created_at
FROM user_codes
WHERE code = @code AND kind = @kind
LIMIT 1;

-- name: MarkUserCodeUsed :execrows
-- Atomic consume: only an unused, unexpired code is marked. 0 rows affected
-- means it was already used (possibly by a concurrent request) or expired.
UPDATE user_codes SET used_at = now()
WHERE id = @id AND used_at IS NULL AND expires_at > now();
