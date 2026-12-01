-- Notes belong to a playthrough, so every request first checks that the user owns
-- it. The note queries then match on playthrough_id too, so a note cannot be
-- reached through some other playthrough's URL.

-- FOR KEY SHARE stops the playthrough being deleted until the transaction ends.
-- name: CheckPlaythrough :one
SELECT id FROM playthroughs WHERE id = $1 AND user_id = $2 FOR KEY SHARE;

-- Oldest first: a notes log reads like a diary.
-- name: ListNotes :many
SELECT * FROM playthrough_notes WHERE playthrough_id = $1 ORDER BY noted_at, id;

-- name: GetNoteForUpdate :one
SELECT * FROM playthrough_notes WHERE id = $1 AND playthrough_id = $2 FOR UPDATE;

-- name: CreateNote :one
INSERT INTO playthrough_notes (playthrough_id, noted_at, body)
VALUES ($1, $2, $3)
RETURNING *;

-- name: UpdateNote :one
UPDATE playthrough_notes
SET noted_at = $2,
    body = $3,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteNote :execrows
DELETE FROM playthrough_notes WHERE id = $1 AND playthrough_id = $2;
