-- name: GetProductPrice :one
SELECT price FROM product_price WHERE product_id = $1;

-- name: CreateOrder :one
INSERT INTO orders (customer_id, product_id, quantity, amount, status)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: CreateOrderSaga :exec
INSERT INTO order_saga (id, order_id, state, payload)
VALUES ($1, $2, $3, $4);

-- name: CreateRelayEventMessage :exec
INSERT INTO relay_event_message (message, event_type)
VALUES ($1, $2);

-- name: GetOrderSagaForUpdate :one
SELECT order_id, state, payload FROM order_saga WHERE id = $1 FOR UPDATE;

-- name: UpdateOrderSagaState :exec
UPDATE order_saga SET state = $2, updated_at = now() WHERE id = $1;

-- name: UpdateOrderStatus :exec
UPDATE orders SET status = $2 WHERE id = $1;
