-- name: CreateUser :one
INSERT INTO users (
    id,
    name,
    date_of_birth
) VALUES (
    $1, $2, $3
) RETURNING *;

-- name: GetUser :one
SELECT * FROM users WHERE id = $1 LIMIT 1;

-- name: ListUsers :many
SELECT * FROM users
WHERE id = $1
ORDER BY id LIMIT $2 OFFSET $3;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;