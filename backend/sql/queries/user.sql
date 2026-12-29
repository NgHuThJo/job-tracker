-- name: GetUser :one
SELECT
    id,
    name,
    email
FROM
    user_account
WHERE
    id = $1;

-- name: RegisterUser :one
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

-- name: GetUserCredentials :one
SELECT
    u.id,
    uc.password_hash
FROM
    user_credentials uc
    INNER JOIN user_account u ON u.id = uc.user_id
WHERE
    u.email = $1;

-- name: DeleteUser :execrows
DELETE FROM user_account
WHERE id = $1;

-- name: CheckEmailExistence :one
SELECT
    EXISTS (
        SELECT
            1
        FROM
            user_account u
        WHERE
            email = $1);
