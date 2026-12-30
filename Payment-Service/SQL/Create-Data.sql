-- Schema of Payment Service. Also used by sqlc (see sqlc.yaml) to generate Go code.

-- One payment per saga. The primary key also stops a command delivered twice from charging twice.
CREATE TABLE payment (
    saga_id     UUID PRIMARY KEY,
    order_id    BIGINT      NOT NULL,
    customer_id BIGINT      NOT NULL,
    amount      BIGINT      NOT NULL CHECK (amount > 0),
    status      VARCHAR(20) NOT NULL CHECK (status IN ('CHARGED', 'DECLINED')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE relay_event_message (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    message         TEXT        NOT NULL,
    event_type      TEXT        NOT NULL, -- also the RabbitMQ routing key
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
