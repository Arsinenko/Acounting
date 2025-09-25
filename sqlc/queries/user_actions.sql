-- name: LogUserAction :one
INSERT INTO user_actions_log (user_id, action_type, entity_type, entity_id, details)
VALUES ($1, $2, $3, $4, $5)
    RETURNING *;

-- name: ListUserActions :many
SELECT * FROM user_actions_log
WHERE
    (CASE WHEN @user_id_filter::uuid IS NOT NULL THEN user_id = @user_id_filter::uuid ELSE TRUE END) AND
    (CASE WHEN @action_type_filter::text IS NOT NULL THEN action_type = @action_type_filter::text ELSE TRUE END) AND
    (action_timestamp BETWEEN @start_date_filter::timestamptz AND @end_date_filter::timestamptz)
ORDER BY action_timestamp DESC
    LIMIT $1 OFFSET $2;