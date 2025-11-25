-- name: AddActorToMovie :exec
INSERT INTO casts (movie_id, actor_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: RemoveActorFromMovie :exec
DELETE FROM casts
WHERE movie_id = $1 AND actor_id = $2;

-- name: ListMovieActors :many
SELECT a.*
FROM actors a
INNER JOIN casts c ON a.id = c.actor_id
WHERE c.movie_id = $1;

-- name: ListActorMovies :many
SELECT m.*
FROM movies m
INNER JOIN casts c ON m.id = c.movie_id
WHERE c.actor_id = $1;
