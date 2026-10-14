-- name: InsertEvent :exec
INSERT INTO events (
    project_id, event_id, event_name, occurred_at, received_at, distinct_id, properties
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
ON CONFLICT (project_id, event_id) DO NOTHING;

-- name: InsertDeadLetter :one
INSERT INTO event_dead_letters (
    project_id, event_id, reason, payload, attempts, failed_at
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING id, project_id, event_id, reason, payload, attempts, failed_at;

-- name: CountEventsByProject :one
SELECT COUNT(*) FROM events WHERE project_id = $1;
