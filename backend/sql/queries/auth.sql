-- name: GetRefreshToken :one
SELECT
    user_id,
    token_hash,
    is_revoked,
    expires_at
FROM
    refresh_token
WHERE
    token_hash = $1;

-- name: CreateRefreshToken :exec
INSERT INTO refresh_token(user_id, token_hash, is_revoked, expires_at)
    VALUES ($1, $2, $3, $4);

-- name: RevokeRefreshToken :execrows
UPDATE
    refresh_token
SET
    is_revoked = TRUE
WHERE
    token_hash = $1
    AND is_revoked = FALSE;

-- name: RevokeAllRefreshTokensByID :exec
UPDATE
    refresh_token
SET
    is_revoked = TRUE
WHERE
    user_id = $1
    AND is_revoked = FALSE;

-- name: DeleteInvalidRefreshTokens :exec
DELETE FROM refresh_token
WHERE is_revoked = TRUE
    OR expires_at < Now();
