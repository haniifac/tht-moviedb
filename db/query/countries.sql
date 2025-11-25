-- name: CreateCountry :one
INSERT INTO countries (code, name)
VALUES ($1, $2)
RETURNING *;

-- name: GetCountry :one
SELECT * FROM countries
WHERE code = $1;

-- name: ListCountries :many
SELECT * FROM countries
ORDER BY code;

-- name: UpdateCountry :one
UPDATE countries
SET name = $2
WHERE code = $1
RETURNING *;

-- name: DeleteCountry :exec
DELETE FROM countries
WHERE code = $1;
