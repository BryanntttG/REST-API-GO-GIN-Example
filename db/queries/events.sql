-- name: CreateEvent :one
INSERT INTO events (name, description, location, datetime, user_id)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetAllEvents :many
SELECT * FROM events;

-- name: GetEventByID :one
SELECT * FROM events WHERE id = $1;

-- name: UpdateEvent :exec
UPDATE events
SET name = $1, description = $2, location = $3, datetime = $4, user_id = $5
WHERE id = $6;

-- name: DeleteEvent :exec
DELETE FROM events WHERE id = $1;
