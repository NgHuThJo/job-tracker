-- name: GetJob :one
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
    id = $1;

-- name: GetJobs :many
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
ORDER BY
    date_applied,
    id
LIMIT $1 OFFSET $2;

-- name: CreateJob :one
INSERT INTO job(user_id, company, role, status, date_applied, deadline, notes,
    url, salary_min, salary_max)
SELECT
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9,
    $10
FROM
    user_account u
WHERE
    u.id = $1
RETURNING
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
    salary_max;

-- name: DeleteJob :execrows
DELETE FROM job
WHERE id = $1;

-- UTILITIY QUERIES
-- name: CountTotalJobs :one
SELECT
    COUNT(*)
FROM
    job;

-- name: CountActiveJobs :one
SELECT
    COUNT(*) FILTER (WHERE status != 'rejected') AS active_jobs
FROM
    job;

-- name: CountRejectedJobs :one
SELECT
    COUNT(*) FILTER (WHERE status = 'rejected') AS rejected_jobs
FROM
    job;

-- name: GetInterviewRate :one
SELECT
    ROUND(COALESCE(COUNT(*) FILTER (WHERE status = ANY (ARRAY['interview',
	'offer']))::NUMERIC / NULLIF(COUNT(*), 0) * 100, 0), 2)::FLOAT8
	AS interview_rate
FROM
    job;

-- name: GetOfferRate :one
SELECT
    ROUND(Coalesce(COUNT(*) FILTER (WHERE status = 'offer')::NUMERIC /
	NULLIF(COUNT(*), 0) * 100, 0), 2)::FLOAT8 AS offer_rate
FROM
    job;

-- name: GetResponseRate :one
SELECT
    ROUND(Coalesce(COUNT(*) FILTER (WHERE status = ANY (ARRAY['interview',
	'offer', 'rejected']))::NUMERIC / NULLIF(COUNT(*), 0) * 100,
	0), 2)::FLOAT8 AS response_rate
FROM
    job;
