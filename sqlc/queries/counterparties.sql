-- name: CreateCounterparty :one
INSERT INTO counterparties (name, type, inn, kpp, legal_address, phone, email, bank_details, contact_person)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
    RETURNING *;

-- name: GetCounterpartyByID :one
SELECT * FROM counterparties
WHERE id = $1 LIMIT 1;

-- name: ListCounterparties :many
SELECT * FROM counterparties
WHERE
    (CASE WHEN @name_filter::text IS NOT NULL THEN name ILIKE '%' || @name_filter::text || '%' ELSE TRUE END) AND
    (CASE WHEN @type_filter::text IS NOT NULL THEN type = @type_filter::text ELSE TRUE END)
ORDER BY name
    LIMIT $1 OFFSET $2;

-- name: UpdateCounterparty :one
UPDATE counterparties
SET
    name = $2,
    type = $3,
    inn = $4,
    kpp = $5,
    legal_address = $6,
    phone = $7,
    email = $8,
    bank_details = $9,
    contact_person = $10,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
    RETURNING *;

-- name: DeleteCounterparty :exec
DELETE FROM counterparties
WHERE id = $1;