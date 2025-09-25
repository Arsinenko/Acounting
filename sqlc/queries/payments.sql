-- name: CreatePayment :one
INSERT INTO payments (transaction_type, amount, payment_date, description, related_to_id, related_to_type, counterparty_id, bank_account)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
    RETURNING *;

-- name: GetPaymentByID :one
SELECT * FROM payments
WHERE id = $1 LIMIT 1;

-- name: ListPayments :many
SELECT * FROM payments
WHERE
    (CASE WHEN @transaction_type_filter::text IS NOT NULL THEN transaction_type = @transaction_type_filter::text ELSE TRUE END) AND
    (CASE WHEN @counterparty_id_filter::uuid IS NOT NULL THEN counterparty_id = @counterparty_id_filter::uuid ELSE TRUE END) AND
    (payment_date BETWEEN @start_date_filter::date AND @end_date_filter::date)
ORDER BY payment_date DESC
    LIMIT $1 OFFSET $2;

-- name: UpdatePayment :one
UPDATE payments
SET
    transaction_type = $2,
    amount = $3,
    payment_date = $4,
    description = $5,
    related_to_id = $6,
    related_to_type = $7,
    counterparty_id = $8,
    bank_account = $9
WHERE id = $1
    RETURNING *;

-- name: DeletePayment :exec
DELETE FROM payments
WHERE id = $1;