-- Whoever signs up first takes over the seeded account instead of making a new
-- one. The password_hash IS NULL test makes this happen only once, even if two
-- people sign up at the same moment: the second one finds no row to update.
-- name: ClaimSeededUser :one
UPDATE users
SET username = sqlc.arg(username), password_hash = sqlc.arg(password_hash)
WHERE id = sqlc.arg(seeded_id) AND password_hash IS NULL
RETURNING id, username;

-- name: CreateUser :one
INSERT INTO users (username, password_hash)
VALUES (sqlc.arg(username), sqlc.arg(password_hash))
RETURNING id, username;

-- name: GetUserForLogin :one
SELECT id, username, password_hash FROM users WHERE lower(username) = lower($1);

-- name: CreateSession :exec
INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3);

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE expires_at <= now();

-- A session that has expired finds no user.
-- name: GetSessionUser :one
SELECT u.id, u.username
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > now();

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;
