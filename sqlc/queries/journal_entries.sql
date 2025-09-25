-- name: CreateJournalEntry :one
INSERT INTO journal_entries (entry_date, description, debit_account, credit_account, amount, source_document_id, source_document_type, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
    RETURNING *;

-- name: GetJournalEntryByID :one
SELECT * FROM journal_entries
WHERE id = $1 LIMIT 1;

-- name: ListJournalEntries :many
SELECT * FROM journal_entries
WHERE
    (entry_date BETWEEN @start_date_filter::date AND @end_date_filter::date) AND
    (CASE WHEN @debit_account_filter::text IS NOT NULL THEN debit_account = @debit_account_filter::text ELSE TRUE END) AND
    (CASE WHEN @credit_account_filter::text IS NOT NULL THEN credit_account = @credit_account_filter::text ELSE TRUE END)
ORDER BY entry_date DESC, created_at DESC
    LIMIT $1 OFFSET $2;

-- name: GetJournalEntriesBySourceDocument :many
SELECT * FROM journal_entries
WHERE source_document_id = $1 AND source_document_type = $2
ORDER BY entry_date DESC;

-- name: UpdateJournalEntry :one
UPDATE journal_entries
SET
    entry_date = $2,
    description = $3,
    debit_account = $4,
    credit_account = $5,
    amount = $6,
    source_document_id = $7,
    source_document_type = $8
WHERE id = $1
    RETURNING *;

-- name: DeleteJournalEntry :exec
DELETE FROM journal_entries
WHERE id = $1;