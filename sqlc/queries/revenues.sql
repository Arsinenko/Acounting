-- name: CreateRevenue :one
INSERT INTO revenues (project_id, customer_id, revenue_type, description, amount, revenue_date, invoice_ref, payment_status, paid_amount)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
    RETURNING *;

-- name: GetRevenueByID :one
SELECT * FROM revenues
WHERE id = $1 LIMIT 1;

-- name: ListRevenues :many
SELECT * FROM revenues
WHERE
    (CASE WHEN @project_id_filter::uuid IS NOT NULL THEN project_id = @project_id_filter::uuid ELSE TRUE END) AND
    (CASE WHEN @customer_id_filter::uuid IS NOT NULL THEN customer_id = @customer_id_filter::uuid ELSE TRUE END) AND
    (CASE WHEN @payment_status_filter::text IS NOT NULL THEN payment_status = @payment_status_filter::text ELSE TRUE END) AND
    (revenue_date BETWEEN @start_date_filter::date AND @end_date_filter::date)
ORDER BY revenue_date DESC
    LIMIT $1 OFFSET $2;

-- name: UpdateRevenue :one
UPDATE revenues
SET
    project_id = $2,
    customer_id = $3,
    revenue_type = $4,
    description = $5,
    amount = $6,
    revenue_date = $7,
    invoice_ref = $8,
    payment_status = $9,
    paid_amount = $10,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
    RETURNING *;

-- name: DeleteRevenue :exec
DELETE FROM revenues
WHERE id = $1;

-- name: GetTotalRevenuesByProject :one
SELECT COALESCE(SUM(amount), 0) FROM revenues
WHERE project_id = $1 AND payment_status != 'cancelled';

-- name: GetTotalPaidRevenuesByProject :one
SELECT COALESCE(SUM(paid_amount), 0) FROM revenues
WHERE project_id = $1 AND payment_status != 'cancelled';