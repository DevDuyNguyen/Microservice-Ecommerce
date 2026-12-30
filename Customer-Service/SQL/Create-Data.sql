--[NOT DONE]: INTEGRITY CONSTAINTS. For ex: customer.Status, referential integrity (cascading).
--[NOT DONE]: Trigger
--

CREATE TABLE Customer (
    ID               BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    Name             VARCHAR(100) NOT NULL,
    Email            VARCHAR(255) NOT NULL UNIQUE,
    PhoneNumber      VARCHAR(20) NOT NULL,
    Password         TEXT NOT NULL,
    Status           VARCHAR(20) NOT NULL,
    PhysicalAddress TEXT NOT NULL
);

CREATE TABLE VerificationToken (
    Token          TEXT PRIMARY KEY,
    Customer_email VARCHAR(255) NOT NULL
        REFERENCES Customer (Email) ON DELETE CASCADE,
    Expires_at     TIMESTAMPTZ NOT NULL
);

CREATE TABLE RelayEventMessage (
    id     BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    Message TEXT NOT NULL,
    EventType TEXT NOT NULL
);

CREATE TABLE PasswordResetToken (
  Token TEXT NOT NULL,
  Customer_id BIGINT PRIMARY KEY NOT NULL REFERENCES Customer(ID),
  Expires_at TIMESTAMPTZ NOT NULL
)