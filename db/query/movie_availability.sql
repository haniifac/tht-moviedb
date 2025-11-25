-- name: AddMovieAvailability :exec
INSERT INTO movie_availability (movie_id, country_code)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: RemoveMovieAvailability :exec
DELETE FROM movie_availability
WHERE movie_id = $1 AND country_code = $2;

-- name: ListMovieAvailability :many
SELECT c.*
FROM countries c
JOIN movie_availability ma ON c.code = ma.country_code
WHERE ma.movie_id = $1;

-- name: ListCountryMovies :many
SELECT m.*
FROM movies m
JOIN movie_availability ma ON m.id = ma.movie_id
WHERE ma.country_code = $1;
