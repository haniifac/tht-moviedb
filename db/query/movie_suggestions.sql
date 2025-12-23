-- name: GetMovieSuggestions :many
SELECT m.id, m.title, m.year
FROM movies m
JOIN movie_availability ma ON ma.movie_id = m.id
WHERE ma.country_code = $1
AND m.genre_id IN (
    SELECT DISTINCT m2.genre_id
    FROM movies m2
    JOIN saved_movies sm ON sm.movie_id = m2.id
    WHERE sm.user_id = $2
)
AND m.id NOT IN (
    SELECT movie_id FROM saved_movies WHERE user_id = $2
)
ORDER BY m.id
LIMIT $3;