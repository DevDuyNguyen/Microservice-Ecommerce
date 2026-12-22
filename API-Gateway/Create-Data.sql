CREATE TABLE Customer (
    ID                 BIGINT PRIMARY KEY,
    Status             VARCHAR(20) NOT NULL,
    LastPasswordUpdate TIMESTAMPTZ NOT NULL
);