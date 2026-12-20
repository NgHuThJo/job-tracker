-- name: GetJobById :one
SELECT
    id,
    user_id,
    company,
    ROLE,
    status,
    date_applied,
    deadline,
    notes,
    url,
    salary_min,
    salary_max
FROM
    job
WHERE
    id = $1
    AND user_id = $2;


-- name: CreateJob :one
INSERT INTO job(user_id, company, role, status, date_applied, deadline, notes, url, salary_min, salary_max)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING
    *;

-- name: DeleteJob :execrows
DELETE FROM job
WHERE id = $1
    AND user_id = $2;

