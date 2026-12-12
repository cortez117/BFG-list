-- Passwords and login sessions.
--
-- password_hash is NULL for the seeded user 1 until someone signs up and takes
-- that account over, and nobody can log in to an account with no password.

-- +goose Up
ALTER TABLE users ADD COLUMN password_hash TEXT;

-- "Ada" and "ada" are the same person, so they cannot both sign up.
CREATE UNIQUE INDEX users_username_lower_key ON users (lower(username));

-- The browser holds a random token. Only its SHA-256 hash is stored here, so a
-- copy of this table cannot be used to log in.
CREATE TABLE sessions (
    token_hash  BYTEA PRIMARY KEY,
    user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at  TIMESTAMPTZ NOT NULL
);

CREATE INDEX ON sessions (user_id);

-- +goose Down
DROP TABLE sessions;
DROP INDEX users_username_lower_key;
ALTER TABLE users DROP COLUMN password_hash;
