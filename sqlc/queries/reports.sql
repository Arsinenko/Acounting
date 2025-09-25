-- name: GetProjectProfitability :one
SELECT
    p.id AS project_id,
    p.name AS project_name,
    p.budget_amount,
    COALESCE(SUM(r.amount) FILTER (WHERE r.payment_status != 'cancelled'), 0) AS total_revenue,
    COALESCE(SUM(e.amount) FILTER (WHERE e.status != 'cancelled'), 0) AS total_expense,
    (COALESCE(SUM(r.amount) FILTER (WHERE r.payment_status != 'cancelled'), 0) - COALESCE(SUM(e.amount) FILTER (WHERE e.status != 'cancelled'), 0)) AS profit
FROM projects p
         LEFT JOIN revenues r ON p.id = r.project_id
         LEFT JOIN expenses e ON p.id = e.project_id
WHERE p.id = $1
GROUP BY p.id, p.name, p.budget_amount;

-- name: GetProjectExpenseDetails :many
SELECT
    e.id AS expense_id,
    e.expense_date,
    e.expense_type,
    e.description,
    e.amount,
    e.status,
    c.name AS counterparty_name,
    c.type AS counterparty_type
FROM expenses e
         LEFT JOIN counterparties c ON e.counterparty_id = c.id
WHERE e.project_id = $1
ORDER BY e.expense_date DESC;

-- name: GetAccountsReceivableAging :many
SELECT
    r.id AS revenue_id,
    p.name AS project_name,
    c.name AS customer_name,
    r.invoice_ref,
    r.amount,
    r.paid_amount,
    (r.amount - r.paid_amount) AS outstanding_amount,
    r.revenue_date,
    CURRENT_DATE - r.revenue_date AS days_past_due
FROM revenues r
         JOIN projects p ON r.project_id = p.id
         JOIN counterparties c ON r.customer_id = c.id
WHERE r.payment_status IN ('unpaid', 'partially_paid')
ORDER BY days_past_due DESC;

-- name: GetAccountsPayableAging :many
SELECT
    e.id AS expense_id,
    p.name AS project_name,
    c.name AS counterparty_name,
    e.document_ref,
    e.amount,
    e.status,
    e.expense_date,
    CURRENT_DATE - e.expense_date AS days_past_due
FROM expenses e
         LEFT JOIN projects p ON e.project_id = p.id
         LEFT JOIN counterparties c ON e.counterparty_id = c.id
WHERE e.status = 'pending' -- или другой статус, означающий неоплаченную задолженность
ORDER BY days_past_due DESC;

-- name: GetBudgetVsActualByProject :one
SELECT
    p.id AS project_id,
    p.name AS project_name,
    p.budget_amount AS project_budget,
    COALESCE(pe.total_amount, 0) AS latest_estimate,
    COALESCE(SUM(e.amount) FILTER (WHERE e.status != 'cancelled'), 0) AS actual_expenses,
    (COALESCE(pe.total_amount, 0) - COALESCE(SUM(e.amount) FILTER (WHERE e.status != 'cancelled'), 0)) AS variance
FROM projects p
         LEFT JOIN (
    SELECT DISTINCT ON (project_id) *
    FROM project_estimates
    ORDER BY project_id, estimate_date DESC, version DESC
) pe ON p.id = pe.project_id
         LEFT JOIN expenses e ON p.id = e.project_id
WHERE p.id = $1
GROUP BY p.id, p.name, p.budget_amount, pe.total_amount;