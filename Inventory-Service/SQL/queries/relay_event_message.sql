-- name: GetRelayEventMessages :many
SELECT id, message, event_type FROM relay_event_message
WHERE next_attempt_at <= now()
ORDER BY id
LIMIT $1
FOR UPDATE SKIP LOCKED;

-- name: DeleteRelayEventMessage :exec
DELETE FROM relay_event_message WHERE id = $1;

-- name: DelayRelayEventMessage :exec
UPDATE relay_event_message SET next_attempt_at = now() + interval '10 seconds' WHERE id = $1;
