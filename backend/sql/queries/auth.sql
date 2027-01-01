-- name: GetRefreshToken :one
SELECT
    user_id,
    token_hash,
    is_revoked,
    expires_at
FROM
    refresh_token
WHERE
    token_hash = $1
ORDER BY
    id ASC
FOR NO KEY UPDATE;

-- FOR UPDATE locks the row on update
-- name: CreateRefreshToken :exec
INSERT INTO refresh_token(user_id, token_hash, is_revoked, expires_at)
    VALUES ($1, $2, $3, $4);

-- name: RevokeRefreshToken :exec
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

-- name: RotateRefreshToken :execrows
UPDATE
    refresh_token
SET
    token_hash = $1,
    is_revoked = FALSE,
    expires_at = $1
WHERE
    token_hash = $2;
