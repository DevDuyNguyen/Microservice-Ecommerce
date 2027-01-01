CREATE TABLE bootstrap_admin (
    name     VARCHAR(20) PRIMARY KEY,
    password VARCHAR(255) NOT NULL,
    state    VARCHAR(20) NOT NULL
);