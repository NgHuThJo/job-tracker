-- name: GetUser :one
SELECT
    id,
    name,
    email
FROM
    user_account
WHERE
    id = $1;

-- name: CreateUser :one
INSERT INTO user_account(email, name)
    VALUES ($1, $2)
RETURNING
    id, email, name;

-- name: CreateUserCredentials :one
INSERT INTO user_credentials(user_id, password_hash)
    VALUES ($1, $2)
RETURNING
    *;

-- name: CreateUserWithCredentials :one
WITH new_user AS (
INSERT INTO user_account(email, name)
        VALUES ($1, $2)
    RETURNING
        id, email, name
), new_credentials AS (
INSERT INTO user_credentials(user_id, password_hash)
    SELECT
        id,
        sqlc.arg(password_hash)
    FROM
        new_user
)
SELECT
    *
FROM
    new_user;

-- name: DeleteUser :execrows
DELETE FROM user_account
WHERE id = $1;
