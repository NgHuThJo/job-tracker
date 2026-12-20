-- name: GetContactById :one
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
    c.id = $1
    AND j.user_id = $2;
