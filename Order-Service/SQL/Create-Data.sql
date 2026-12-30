CREATE TABLE product_price (
    product_id BIGINT PRIMARY KEY,
    price      BIGINT NOT NULL CHECK (price > 0)
);

CREATE TABLE orders (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    customer_id BIGINT      NOT NULL,
    product_id  BIGINT      NOT NULL,
    quantity    INT         NOT NULL CHECK (quantity > 0),
    amount      BIGINT      NOT NULL CHECK (amount > 0),
    status      VARCHAR(20) NOT NULL CHECK (status IN ('PENDING', 'CONFIRMED', 'REJECTED')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE order_saga (
    id         UUID PRIMARY KEY,
    order_id   BIGINT      NOT NULL UNIQUE REFERENCES orders (id),
    state      VARCHAR(30) NOT NULL,
    payload    JSONB       NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE relay_event_message (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    message         TEXT        NOT NULL,
    event_type      TEXT        NOT NULL, -- also the RabbitMQ routing key
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO product_price (product_id, price) VALUES (1, 100), (2, 600);