-- Every query here filters by user_id, so one user can never reach another's
-- playthroughs.
--
-- sqlc.embed(p) puts all of a table's columns into one nested Go struct. The
-- platform needs a LEFT JOIN because a playthrough may not have one.

-- Filters: an empty list or a NULL year switches that filter off. Values within
-- one list are alternatives (OR); the different filters must all match (AND).
--
-- Sorting: a parameter cannot stand in for a column name, so CASE picks the
-- value to sort by. A CASE has a single type, hence one each for numbers, dates
-- and text. Only the one matching sort_by is non-NULL, and each needs its own
-- ascending and descending line. Rows without the value always come last, and
-- name then id break ties.
-- name: ListPlaythroughs :many
SELECT sqlc.embed(p),
       sqlc.embed(g),
       pl.name AS platform_name,
       (SELECT count(*) FROM playthrough_notes n WHERE n.playthrough_id = p.id) AS notes_count
FROM playthroughs p
JOIN games g ON g.id = p.game_id
LEFT JOIN platforms pl ON pl.id = p.platform_id
CROSS JOIN LATERAL (
    SELECT
        CASE sqlc.arg(sort_by)::text
            WHEN 'added' THEN p.id
            WHEN 'rating' THEN p.rating
            WHEN 'time_to_beat' THEN g.time_to_beat_minutes
        END AS number_key,
        CASE sqlc.arg(sort_by)::text
            WHEN 'started_on' THEN p.started_on
            WHEN 'completed_on' THEN p.completed_on
        END AS date_key,
        CASE sqlc.arg(sort_by)::text
            WHEN 'name' THEN lower(g.name)
            WHEN 'platform' THEN lower(pl.name)
            -- A game with several genres sorts by the first one alphabetically.
            WHEN 'genre' THEN (SELECT min(lower(gn.name))
                               FROM game_genres gg
                               JOIN genres gn ON gn.id = gg.genre_id
                               WHERE gg.game_id = g.id)
        END AS text_key
) AS sort
WHERE p.user_id = sqlc.arg(user_id)
  AND (coalesce(cardinality(sqlc.arg(statuses)::text[]), 0) = 0
       OR p.status = ANY(sqlc.arg(statuses)::text[]))
  AND (coalesce(cardinality(sqlc.arg(platform_ids)::bigint[]), 0) = 0
       OR p.platform_id = ANY(sqlc.arg(platform_ids)::bigint[]))
  AND (coalesce(cardinality(sqlc.arg(genre_ids)::bigint[]), 0) = 0
       OR EXISTS (SELECT 1 FROM game_genres gg
                  WHERE gg.game_id = p.game_id
                    AND gg.genre_id = ANY(sqlc.arg(genre_ids)::bigint[])))
  AND (sqlc.narg(started_year)::int IS NULL
       OR EXTRACT(YEAR FROM p.started_on) = sqlc.narg(started_year)::int)
  AND (sqlc.narg(completed_year)::int IS NULL
       OR EXTRACT(YEAR FROM p.completed_on) = sqlc.narg(completed_year)::int)
ORDER BY
    CASE WHEN NOT sqlc.arg(descending)::boolean THEN sort.number_key END ASC NULLS LAST,
    CASE WHEN sqlc.arg(descending)::boolean THEN sort.number_key END DESC NULLS LAST,
    CASE WHEN NOT sqlc.arg(descending)::boolean THEN sort.date_key END ASC NULLS LAST,
    CASE WHEN sqlc.arg(descending)::boolean THEN sort.date_key END DESC NULLS LAST,
    CASE WHEN NOT sqlc.arg(descending)::boolean THEN sort.text_key END ASC NULLS LAST,
    CASE WHEN sqlc.arg(descending)::boolean THEN sort.text_key END DESC NULLS LAST,
    lower(g.name),
    p.id;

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
INSERT INTO playthroughs (user_id, game_id, platform_id, status, started_on, completed_on, rating, final_thoughts, minutes_played)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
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
    minutes_played = $9,
    updated_at = now()
WHERE id = $1;

-- name: DeletePlaythrough :execrows
DELETE FROM playthroughs WHERE id = $1 AND user_id = $2;
