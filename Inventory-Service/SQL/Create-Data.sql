-- Schema of Inventory Service. Also used by sqlc (see sqlc.yaml) to generate Go code.

CREATE TABLE stock (
    product_id BIGINT PRIMARY KEY,
    quantity   INT NOT NULL CHECK (quantity >= 0)
);

-- one row per command already handled: RabbitMQ can deliver the same command twice
CREATE TABLE processed_command (
    saga_id UUID NOT NULL,
    command TEXT NOT NULL,
    reply   TEXT NOT NULL,
    PRIMARY KEY (saga_id, command)
);

CREATE TABLE relay_event_message (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    message         TEXT        NOT NULL,
    event_type      TEXT        NOT NULL, -- also the RabbitMQ routing key
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- same products as product_price of Order Service
INSERT INTO stock (product_id, quantity) VALUES (1, 10), (2, 5);
