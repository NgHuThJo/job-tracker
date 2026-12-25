-- name: GetContact :one
SELECT
    c.id,
    c.job_id,
    c.name,
    c.outreach_method,
    c.role,
    c.outreach_date,
    c.followup_date,
    c.response_status,
    c.notes
FROM
    contact c
    INNER JOIN job j ON j.id = c.job_id
WHERE
    c.id = $1;

-- name: CreateContact :one
INSERT INTO contact(job_id, name, outreach_method, role, followup_date,
    response_status, notes)
SELECT
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7
FROM
    job j
WHERE
    j.id = $1
RETURNING
    id,
    job_id,
    name,
    outreach_method,
    outreach_date,
    ROLE,
    followup_date,
    response_status,
    notes;

-- name: DeleteContact :execrows
DELETE FROM contact c
WHERE c.id = $1
    AND EXISTS (
        SELECT
            1
        FROM
            job j
        WHERE
            j.id = c.job_id);
