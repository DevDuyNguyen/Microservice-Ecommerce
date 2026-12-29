-- name: InsertNewCustomerAccount :exec
INSERT INTO Customer (ID, Status, LastPasswordUpdate)
VALUES ($1, $2, $3)
ON CONFLICT (ID) DO NOTHING;

-- name: UpdateCustomerStatus :exec
UPDATE Customer SET Status = $1 WHERE ID = $2;

-- name: UpdateCustomerLastPasswordChange :exec
UPDATE Customer SET LastPasswordUpdate = $1 WHERE ID = $2;