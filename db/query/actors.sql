-- name: CreateActor :one
INSERT INTO actors (name)
VALUES ($1)
RETURNING *;

-- name: GetActor :one
SELECT * FROM actors
WHERE id = $1 LIMIT 1;

-- name: ListActors :many
SELECT * FROM actors
ORDER BY id;

-- name: UpdateActor :one
UPDATE actors
SET name = $2
WHERE id = $1
RETURNING *;

-- name: DeleteActor :exec
DELETE FROM actors
WHERE id = $1;
