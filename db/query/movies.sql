-- name: CreateMovie :one
INSERT INTO movies (title, year, genre_id)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetMovie :one
SELECT * FROM movies
WHERE id = $1 LIMIT 1;

-- name: ListMovies :many
SELECT 
    m.id,
    m.title,
    m.year
FROM movies m
JOIN movie_availability ma
    ON ma.movie_id = m.id
WHERE 
    ma.country_code = $1
    AND m.genre_id = $2
ORDER BY 
    m.year * CASE 
        WHEN @sort::text = 'ASC'  THEN 1
        WHEN @sort::text = 'DESC' THEN -1
        ELSE -1
    END
LIMIT $3 OFFSET $4;

-- name: CountMovies :one
SELECT COUNT(*)
FROM movies m
JOIN movie_availability ma
    ON ma.movie_id = m.id
WHERE 
    ma.country_code = $1
    AND m.genre_id = $2;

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

-- name: GetMovieWithGenre :one
SELECT m.id, m.title, m.year, g.name as genre_name
FROM movies m
JOIN genres g ON g.id = m.genre_id
WHERE m.id = $1;