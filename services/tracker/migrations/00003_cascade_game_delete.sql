-- Deleting a game also deletes its playthroughs. Their notes already cascade
-- from playthroughs, so those go too.
--
-- Postgres cannot change a foreign key's delete rule in place, so the constraint
-- is dropped and added again under the same name.

-- +goose Up
ALTER TABLE playthroughs
    DROP CONSTRAINT playthroughs_game_id_fkey,
    ADD CONSTRAINT playthroughs_game_id_fkey
        FOREIGN KEY (game_id) REFERENCES games(id) ON DELETE CASCADE;

-- +goose Down
ALTER TABLE playthroughs
    DROP CONSTRAINT playthroughs_game_id_fkey,
    ADD CONSTRAINT playthroughs_game_id_fkey
        FOREIGN KEY (game_id) REFERENCES games(id);
