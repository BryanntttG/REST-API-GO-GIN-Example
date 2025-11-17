-- name: RegisterForEvent :exec
INSERT INTO registrations (user_id, event_id)
VALUES ($1, $2);

-- name: CancelRegistration :exec
DELETE FROM registrations
WHERE user_id = $1 AND event_id = $2;
