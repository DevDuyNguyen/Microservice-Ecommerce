-- CRUD queries for table employee. Run `sqlc generate` in Employee-Service/ after editing this file.

-- name: CreateEmployee :one
INSERT INTO employee (name, image_url, role, email, phone_number, address, password, status)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetEmployeeByID :one
SELECT * FROM employee
WHERE id = $1;

-- name: GetEmployeeByEmail :one
SELECT * FROM employee
WHERE email = $1;

-- name: IsEmployeeEmailExisted :one
SELECT EXISTS (SELECT 1 FROM employee WHERE email = $1);

-- name: ListEmployees :many
SELECT * FROM employee
ORDER BY id
LIMIT $1 OFFSET $2;

-- name: UpdateEmployee :one
UPDATE employee
SET name         = $2,
    image_url    = $3,
    role         = $4,
    email        = $5,
    phone_number = $6,
    address      = $7,
    updated_at   = now()
WHERE id = $1
RETURNING *;

-- name: DeleteEmployee :execrows
DELETE FROM employee
WHERE id = $1;
