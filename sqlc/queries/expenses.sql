-- name: CreateExpense :one
INSERT INTO expenses (project_id, counterparty_id, expense_type, description, amount, expense_date, document_ref, status)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
    RETURNING *;

-- name: GetExpenseByID :one
SELECT * FROM expenses
WHERE id = $1 LIMIT 1;

-- name: ListExpenses :many
SELECT * FROM expenses
WHERE
    (CASE WHEN @project_id_filter::uuid IS NOT NULL THEN project_id = @project_id_filter::uuid ELSE TRUE END) AND
    (CASE WHEN @counterparty_id_filter::uuid IS NOT NULL THEN counterparty_id = @counterparty_id_filter::uuid ELSE TRUE END) AND
    (CASE WHEN @expense_type_filter::text IS NOT NULL THEN expense_type = @expense_type_filter::text ELSE TRUE END) AND
    (CASE WHEN @status_filter::text IS NOT NULL THEN status = @status_filter::text ELSE TRUE END) AND
    (expense_date BETWEEN @start_date_filter::date AND @end_date_filter::date)
ORDER BY expense_date DESC
    LIMIT $1 OFFSET $2;

-- name: UpdateExpense :one
UPDATE expenses
SET
    project_id = $2,
    counterparty_id = $3,
    expense_type = $4,
    description = $5,
    amount = $6,
    expense_date = $7,
    document_ref = $8,
    status = $9,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
    RETURNING *;

-- name: DeleteExpense :exec
DELETE FROM expenses
WHERE id = $1;

-- name: GetTotalExpensesByProject :one
SELECT COALESCE(SUM(amount), 0) FROM expenses
WHERE project_id = $1 AND status != 'cancelled';

-- name: CreateMaterialExpense :one
INSERT INTO material_expenses (expense_id, material_name, unit, quantity, unit_price)
VALUES ($1, $2, $3, $4, $5)
    RETURNING *;

-- name: GetMaterialExpensesByExpenseID :many
SELECT * FROM material_expenses
WHERE expense_id = $1;

-- name: UpdateMaterialExpense :one
UPDATE material_expenses
SET
    material_name = $2,
    unit = $3,
    quantity = $4,
    unit_price = $5
WHERE id = $1
    RETURNING *;

-- name: DeleteMaterialExpense :exec
DELETE FROM material_expenses
WHERE id = $1;

-- name: CreatePayrollExpense :one
INSERT INTO payroll_expenses (expense_id, employee_name, position, period_start, period_end, hourly_rate, hours_worked, salary_amount)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
    RETURNING *;

-- name: GetPayrollExpensesByExpenseID :many
SELECT * FROM payroll_expenses
WHERE expense_id = $1;

-- name: UpdatePayrollExpense :one
UPDATE payroll_expenses
SET
    employee_name = $2,
    position = $3,
    period_start = $4,
    period_end = $5,
    hourly_rate = $6,
    hours_worked = $7,
    salary_amount = $8
WHERE id = $1
    RETURNING *;

-- name: DeletePayrollExpense :exec
DELETE FROM payroll_expenses
WHERE id = $1;