-- name: SaveMovie :exec
INSERT INTO saved_movies (user_id, movie_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: UnsaveMovie :exec
DELETE FROM saved_movies
WHERE user_id = $1 AND movie_id = $2;

-- name: ListUserSavedMovies :many
SELECT m.*
FROM movies m
JOIN saved_movies sm ON m.id = sm.movie_id
WHERE sm.user_id = $1
ORDER BY sm.date_added DESC;

-- name: GetSavedMovie :one
SELECT *
FROM saved_movies
WHERE user_id = $1 AND movie_id = $2;
