-- How long a playthrough actually took, if the player wrote it down. Whole
-- minutes, like games.time_to_beat_minutes. NULL means "not recorded".

-- +goose Up
ALTER TABLE playthroughs
    ADD COLUMN minutes_played INTEGER CHECK (minutes_played > 0);

-- +goose Down
ALTER TABLE playthroughs
    DROP COLUMN minutes_played;
