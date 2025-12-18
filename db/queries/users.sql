-- SQLC will read these SQL queries and generate type-safe Go code
-- The comments with special syntax (-- name:) tell SQLC what to generate

-- Why :one? Returns a single row (one user)
-- name: CreateUser :one
INSERT INTO users (name, dob)
VALUES ($1, $2)
RETURNING id, name, dob, created_at, updated_at;

-- Why :one? Get a single user by ID
-- name: GetUserByID :one
SELECT id, name, dob, created_at, updated_at
FROM users
WHERE id = $1;

-- Why :many? Returns multiple rows (list of all users)
-- name: ListUsers :many
SELECT id, name, dob, created_at, updated_at
FROM users
ORDER BY id ASC
LIMIT $1 OFFSET $2;

-- Why :one? Update returns the updated user
-- name: UpdateUser :one
UPDATE users
SET name = $2, dob = $3, updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING id, name, dob, created_at, updated_at;

-- Why :exec? Delete doesn't return data, just executes
-- name: DeleteUser :exec
DELETE FROM users
WHERE id = $1;

-- Why :one? Count total users for pagination
-- name: CountUsers :one
SELECT COUNT(*) FROM users;
