-- Every query here filters by user_id, so one user can never reach another's
-- playthroughs.
--
-- sqlc.embed(p) puts all of a table's columns into one nested Go struct. The
-- platform needs a LEFT JOIN because a playthrough may not have one.

-- name: ListPlaythroughs :many
SELECT sqlc.embed(p),
       sqlc.embed(g),
       pl.name AS platform_name,
       (SELECT count(*) FROM playthrough_notes n WHERE n.playthrough_id = p.id) AS notes_count
FROM playthroughs p
JOIN games g ON g.id = p.game_id
LEFT JOIN platforms pl ON pl.id = p.platform_id
WHERE p.user_id = $1
ORDER BY p.id DESC;

-- name: GetPlaythrough :one
SELECT sqlc.embed(p),
       sqlc.embed(g),
       pl.name AS platform_name
FROM playthroughs p
JOIN games g ON g.id = p.game_id
LEFT JOIN platforms pl ON pl.id = p.platform_id
WHERE p.id = $1 AND p.user_id = $2;

-- name: GetPlaythroughForUpdate :one
SELECT * FROM playthroughs WHERE id = $1 AND user_id = $2 FOR UPDATE;

-- name: CreatePlaythrough :one
INSERT INTO playthroughs (user_id, game_id, platform_id, status, started_on, completed_on, rating, final_thoughts)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id;

-- name: UpdatePlaythrough :exec
UPDATE playthroughs
SET game_id = $2,
    platform_id = $3,
    status = $4,
    started_on = $5,
    completed_on = $6,
    rating = $7,
    final_thoughts = $8,
    updated_at = now()
WHERE id = $1;

-- name: DeletePlaythrough :execrows
DELETE FROM playthroughs WHERE id = $1 AND user_id = $2;
