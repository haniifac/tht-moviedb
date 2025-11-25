-- name: SaveMovie :exec
INSERT INTO saved_movies (user_id, movie_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: UnsaveMovie :exec
DELETE FROM saved_movies
WHERE user_id = $1 AND movie_id = $2;

-- name: ListUserSavedMoviesAsc :many
SELECT 
    m.id,
    m.title,
    m.year
FROM movies m
JOIN saved_movies sm
    ON sm.movie_id = m.id
JOIN movie_availability ma
    ON ma.movie_id = m.id
WHERE 
    sm.user_id = $1
    AND ma.country_code = $2
ORDER BY m.year ASC
LIMIT $3 OFFSET $4;

-- name: ListUserSavedMoviesDesc :many
SELECT 
    m.id,
    m.title,
    m.year
FROM movies m
JOIN saved_movies sm
    ON sm.movie_id = m.id
JOIN movie_availability ma
    ON ma.movie_id = m.id
WHERE 
    sm.user_id = $1
    AND ma.country_code = $2
ORDER BY m.year DESC
LIMIT $3 OFFSET $4;

-- name: GetSavedMovie :one
SELECT *
FROM saved_movies
WHERE user_id = $1 AND movie_id = $2;
