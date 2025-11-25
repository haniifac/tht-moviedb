-- name: CreateMovie :one
INSERT INTO movies (title, year, genre_id)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetMovie :one
SELECT * FROM movies
WHERE id = $1 LIMIT 1;

-- name: ListMovies :many
SELECT * FROM movies
ORDER BY id;

-- name: UpdateMovie :one
UPDATE movies
SET title = $2,
    year = $3,
    genre_id = $4
WHERE id = $1
RETURNING *;

-- name: DeleteMovie :exec
DELETE FROM movies
WHERE id = $1;