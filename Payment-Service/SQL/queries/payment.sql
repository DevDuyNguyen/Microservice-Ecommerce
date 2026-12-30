-- name: CreatePayment :execrows
INSERT INTO payment (saga_id, order_id, customer_id, amount, status)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT DO NOTHING;

-- name: GetPaymentStatus :one
SELECT status FROM payment WHERE saga_id = $1;

-- name: CreateRelayEventMessage :exec
INSERT INTO relay_event_message (message, event_type)
VALUES ($1, $2);
