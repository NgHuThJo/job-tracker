-- name: GetUserById :one
SELECT id, name, email
FROM user_account
WHERE id = $1
LIMIT 1;

-- name: CreateUser :one
INSERT INTO user_account (user_credentials_id, email, name)
VALUES ($1, $2, $3)
RETURNING *;

-- name: CreateUserCredentials :one
INSERT INTO user_credentials (password_hash)
VALUES ($1)
RETURNING *;

-- name CreateUserWithCredentials :one
WITH new_user AS (
    INSERT INTO user_account (email, name)
    VALUES ($1, $2)
    RETURNING *
)
INSERT INTO user_credentials (user_id, password_hash)
SELECT id, $3 FROM new_user
RETURNING *;

