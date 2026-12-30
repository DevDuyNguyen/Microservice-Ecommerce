-- name: DecreaseStock :execrows
UPDATE stock SET quantity = quantity - @amount::int
WHERE product_id = @product_id AND quantity >= @amount::int;

-- name: IncreaseStock :execrows
UPDATE stock SET quantity = quantity + @amount::int
WHERE product_id = @product_id;

-- name: ClaimCommand :execrows
INSERT INTO processed_command (saga_id, command, reply)
VALUES ($1, $2, '')
ON CONFLICT DO NOTHING;

-- name: SetCommandReply :exec
UPDATE processed_command SET reply = $3 WHERE saga_id = $1 AND command = $2;

-- name: GetCommandReply :one
SELECT reply FROM processed_command WHERE saga_id = $1 AND command = $2;

-- name: CreateRelayEventMessage :exec
INSERT INTO relay_event_message (message, event_type)
VALUES ($1, $2);
