-- name: ListGenres :many
SELECT id, name FROM genres ORDER BY name;

-- name: ListPlatforms :many
SELECT id, name FROM platforms ORDER BY name;
