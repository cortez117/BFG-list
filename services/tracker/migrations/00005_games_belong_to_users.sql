-- Each game belongs to one user, so users see only the games they added. Two
-- users can each have their own copy of the same IGDB game.
--
-- Games that exist already go to user 1, the account every request has used so
-- far.

-- +goose Up
ALTER TABLE games ADD COLUMN user_id BIGINT REFERENCES users(id) ON DELETE CASCADE;
UPDATE games SET user_id = 1;
ALTER TABLE games ALTER COLUMN user_id SET NOT NULL;
CREATE INDEX ON games (user_id);

-- An IGDB game can be added once per user, not once overall. Rows with no igdb_id
-- never clash, because NULL is never equal to NULL.
ALTER TABLE games DROP CONSTRAINT games_igdb_id_key;
ALTER TABLE games ADD CONSTRAINT games_user_id_igdb_id_key UNIQUE (user_id, igdb_id);

-- A playthrough must use a game of its own user. The foreign key names both
-- columns, so the database refuses anything else. It needs a unique pair on games
-- to point at, and keeps its old name, which the Go code recognises.
ALTER TABLE games ADD CONSTRAINT games_id_user_id_key UNIQUE (id, user_id);
ALTER TABLE playthroughs
    DROP CONSTRAINT playthroughs_game_id_fkey,
    ADD CONSTRAINT playthroughs_game_id_fkey
        FOREIGN KEY (game_id, user_id) REFERENCES games(id, user_id) ON DELETE CASCADE;

-- +goose Down
-- Fails if two users have added the same IGDB game, as it should: the old schema
-- cannot hold both.
ALTER TABLE playthroughs
    DROP CONSTRAINT playthroughs_game_id_fkey,
    ADD CONSTRAINT playthroughs_game_id_fkey
        FOREIGN KEY (game_id) REFERENCES games(id) ON DELETE CASCADE;
ALTER TABLE games DROP CONSTRAINT games_id_user_id_key;
ALTER TABLE games DROP CONSTRAINT games_user_id_igdb_id_key;
ALTER TABLE games ADD CONSTRAINT games_igdb_id_key UNIQUE (igdb_id);
ALTER TABLE games DROP COLUMN user_id;
