-- Schema of Employee Service. Also used by sqlc (see sqlc.yaml) to generate Go code.
-- Column names are snake_case so sqlc generates readable Go field names (phone_number -> PhoneNumber).

CREATE TABLE employee (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name         VARCHAR(100) NOT NULL,
    image_url    TEXT         NOT NULL DEFAULT '', -- link to the employee's image, '' = no image
    role         VARCHAR(20)  NOT NULL CHECK (role IN ('Bootstrap Admin', 'Admin', 'Inventory Manager', 'Warehouse Staff', 'Fulfillment Staff', 'Carrier')),
    email        VARCHAR(255) NOT NULL UNIQUE,
    phone_number VARCHAR(20)  NOT NULL,
    address      TEXT         NOT NULL,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    Password         TEXT NOT NULL,
    Status       VARCHAR(20) NOT NULL
);
