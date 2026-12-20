-- name: GetInterviewById :one
SELECT
    i.id,
    i.job_id,
    i.round,
    i.scheduled_date,
    i.notes,
    i.outcome
FROM
    interview i
    INNER JOIN job j ON j.id = i.job_id
WHERE
    i.id = $1
    AND j.user_id = $2;

-- name: CreateInterview :one
INSERT INTO interview(job_id, round, scheduled_date, notes, outcome)
    VALUES ($1, $2, $3, $4, $5)
RETURNING
    *;

-- name: DeleteInterview :execrows
DELETE FROM interview i USING job j
WHERE j.id = i.job_id
    AND i.id = $1
    AND j.user_id = $2;
