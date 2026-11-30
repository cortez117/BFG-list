-- Oldest first: a notes log reads like a diary.
-- name: ListNotes :many
SELECT * FROM playthrough_notes WHERE playthrough_id = $1 ORDER BY noted_at, id;
