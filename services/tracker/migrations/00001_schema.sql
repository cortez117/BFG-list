-- The schema from docs/SPEC.md section 4.

-- +goose Up
CREATE TABLE users (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username    TEXT NOT NULL UNIQUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE games (
    id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    igdb_id               BIGINT UNIQUE,          -- NULL for manually entered games
    name                  TEXT NOT NULL,
    cover_url             TEXT,
    release_year          SMALLINT,
    time_to_beat_minutes  INTEGER CHECK (time_to_beat_minutes > 0),
    time_to_beat_source   TEXT CHECK (time_to_beat_source IN ('igdb', 'manual')),
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE genres (
    id    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name  TEXT NOT NULL UNIQUE
);

CREATE TABLE game_genres (
    game_id   BIGINT NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    genre_id  BIGINT NOT NULL REFERENCES genres(id),
    PRIMARY KEY (game_id, genre_id)
);

CREATE TABLE platforms (
    id    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name  TEXT NOT NULL UNIQUE
);

CREATE TABLE playthroughs (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id         BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    game_id         BIGINT NOT NULL REFERENCES games(id),
    platform_id     BIGINT REFERENCES platforms(id),
    status          TEXT NOT NULL DEFAULT 'backlog'
                    CHECK (status IN ('backlog', 'playing', 'completed', 'dropped')),
    started_on      DATE,
    completed_on    DATE CHECK (completed_on IS NULL OR started_on IS NULL OR completed_on >= started_on),
    rating          NUMERIC(3,1) CHECK (rating >= 0 AND rating <= 10),
    final_thoughts  TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX ON playthroughs (user_id);
CREATE INDEX ON playthroughs (game_id);

CREATE TABLE playthrough_notes (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    playthrough_id  BIGINT NOT NULL REFERENCES playthroughs(id) ON DELETE CASCADE,
    noted_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    body            TEXT NOT NULL CHECK (length(body) > 0),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX ON playthrough_notes (playthrough_id, noted_at);

-- +goose Down
-- Drop in reverse order, so nothing is dropped while another table references it.
DROP TABLE playthrough_notes;
DROP TABLE playthroughs;
DROP TABLE platforms;
DROP TABLE game_genres;
DROP TABLE genres;
DROP TABLE games;
DROP TABLE users;
