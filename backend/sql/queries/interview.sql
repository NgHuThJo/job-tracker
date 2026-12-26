-- name: GetInterview :one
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
    i.id = $1;

-- name: CreateInterview :one
INSERT INTO interview(job_id, round, scheduled_date, notes, outcome)
SELECT
    $1,
    $2,
    $3,
    $4,
    $5
FROM
    job j
WHERE
    j.id = $1
RETURNING
    id,
    job_id,
    round,
    scheduled_date,
    notes,
    outcome;

-- name: DeleteInterview :execrows
DELETE FROM interview i
WHERE i.id = $1
    AND EXISTS (
        SELECT
            1
        FROM
            job j
        WHERE
            j.id = i.job_id);
