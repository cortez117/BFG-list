-- The comment above each query names the Go method sqlc generates.
-- :one returns a single row, :many a slice, :exec nothing but an error.

-- name: ListGames :many
SELECT * FROM games WHERE user_id = $1 ORDER BY lower(name), id;

-- name: GetGame :one
SELECT * FROM games WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id);

-- FOR UPDATE locks the row until the transaction ends, so two edits to the same
-- game cannot overwrite each other.
-- name: GetGameForUpdate :one
SELECT * FROM games WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) FOR UPDATE;

-- name: CreateGame :one
INSERT INTO games (user_id, name, cover_url, release_year, time_to_beat_minutes, time_to_beat_source)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: UpdateGame :one
UPDATE games
SET name = $2,
    cover_url = $3,
    release_year = $4,
    time_to_beat_minutes = $5,
    time_to_beat_source = $6,
    updated_at = now()
WHERE id = $1 AND user_id = $7
RETURNING *;

-- The database also removes the game's genre links, playthroughs and notes
-- (ON DELETE CASCADE). :execrows returns how many games were deleted.
-- name: DeleteGame :execrows
DELETE FROM games WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id);

-- Fetches the genres of many games in one query, instead of one query per game.
-- name: ListGenresForGames :many
SELECT gg.game_id, g.id, g.name
FROM game_genres gg
JOIN genres g ON g.id = gg.genre_id
WHERE gg.game_id = ANY(sqlc.arg(game_ids)::bigint[])
ORDER BY g.name;

-- name: AddGameGenres :exec
INSERT INTO game_genres (game_id, genre_id)
SELECT sqlc.arg(game_id)::bigint, unnest(sqlc.arg(genre_ids)::bigint[]);

-- name: DeleteGameGenres :exec
DELETE FROM game_genres WHERE game_id = $1;

-- name: GetGameByIGDBID :one
SELECT * FROM games WHERE user_id = $1 AND igdb_id = $2;

-- name: ListGamesByIGDBIDs :many
SELECT id, igdb_id FROM games
WHERE user_id = sqlc.arg(user_id) AND igdb_id = ANY(sqlc.arg(igdb_ids)::bigint[]);

-- Returns no row when this user imported the game before.
-- name: CreateImportedGame :one
INSERT INTO games (user_id, igdb_id, name, cover_url, release_year, time_to_beat_minutes, time_to_beat_source)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (user_id, igdb_id) DO NOTHING
RETURNING id;

-- name: AddGenres :exec
INSERT INTO genres (name)
SELECT unnest(sqlc.arg(names)::text[])
ON CONFLICT (name) DO NOTHING;

-- name: AddGameGenresByName :exec
INSERT INTO game_genres (game_id, genre_id)
SELECT sqlc.arg(game_id)::bigint, id FROM genres WHERE name = ANY(sqlc.arg(names)::text[]);
