-- name: UpsertToken :exec
INSERT INTO tokens (id, user_id, jti, kind, expires_at, revoked_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (id) DO UPDATE
SET jti        = EXCLUDED.jti,
    expires_at = EXCLUDED.expires_at,
    revoked_at = EXCLUDED.revoked_at,
    version    = tokens.version + 1,
    updated_at = now();

-- name: GetTokenByJTI :one
SELECT id, user_id, jti, kind, expires_at, revoked_at, created_at, version, updated_at
FROM tokens
WHERE jti = $1
LIMIT 1;

-- name: RevokeAllUserTokens :exec
UPDATE tokens SET revoked_at = NOW()
WHERE user_id = $1 AND revoked_at IS NULL;

-- name: DeleteExpiredTokens :exec
DELETE FROM tokens WHERE expires_at < NOW();
