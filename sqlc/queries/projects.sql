-- name: CreateProject :one
INSERT INTO projects (name, description, start_date, end_date, status, budget_amount, estimated_cost, customer_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
    RETURNING *;

-- name: GetProjectByID :one
SELECT * FROM projects
WHERE id = $1 LIMIT 1;

-- name: ListProjects :many
SELECT * FROM projects
WHERE
    (CASE WHEN @status_filter::text IS NOT NULL THEN status = @status_filter::text ELSE TRUE END) AND
    (CASE WHEN @customer_id_filter::uuid IS NOT NULL THEN customer_id = @customer_id_filter::uuid ELSE TRUE END)
ORDER BY start_date DESC
    LIMIT $1 OFFSET $2;

-- name: UpdateProject :one
UPDATE projects
SET
    name = $2,
    description = $3,
    start_date = $4,
    end_date = $5,
    status = $6,
    budget_amount = $7,
    estimated_cost = $8,
    customer_id = $9,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
    RETURNING *;

-- name: DeleteProject :exec
DELETE FROM projects
WHERE id = $1;

-- name: GetProjectWithCustomer :one
SELECT
    p.id, p.name, p.description, p.start_date, p.end_date, p.status, p.budget_amount, p.estimated_cost, p.created_at, p.updated_at,
    c.id AS customer_id, c.name AS customer_name, c.type AS customer_type
FROM projects p
         JOIN counterparties c ON p.customer_id = c.id
WHERE p.id = $1 LIMIT 1;

-- name: CreateProjectEstimate :one
INSERT INTO project_estimates (project_id, version, estimate_date, total_amount, details)
VALUES ($1, $2, $3, $4, $5)
    RETURNING *;

-- name: GetProjectEstimatesByProjectID :many
SELECT * FROM project_estimates
WHERE project_id = $1
ORDER BY estimate_date DESC, version DESC;