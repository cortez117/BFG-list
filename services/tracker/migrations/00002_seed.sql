-- Data the app needs before anyone enters anything.

-- +goose Up

-- Single-user mode: every request acts as user 1 until accounts arrive in M5.
-- The id column is generated, so inserting a chosen id needs OVERRIDING, and the
-- generator then has to be moved past it.
INSERT INTO users (id, username) OVERRIDING SYSTEM VALUE VALUES (1, 'default');
ALTER TABLE users ALTER COLUMN id RESTART WITH 2;

INSERT INTO platforms (name) VALUES
    ('PC'),
    ('Mac'),
    ('Linux'),
    ('Steam Deck'),
    ('PlayStation'),
    ('PlayStation 2'),
    ('PlayStation 3'),
    ('PlayStation 4'),
    ('PlayStation 5'),
    ('PSP'),
    ('PlayStation Vita'),
    ('Xbox'),
    ('Xbox 360'),
    ('Xbox One'),
    ('Xbox Series X|S'),
    ('NES'),
    ('SNES'),
    ('Nintendo 64'),
    ('GameCube'),
    ('Wii'),
    ('Wii U'),
    ('Nintendo Switch'),
    ('Nintendo Switch 2'),
    ('Game Boy'),
    ('Game Boy Color'),
    ('Game Boy Advance'),
    ('Nintendo DS'),
    ('Nintendo 3DS'),
    ('Sega Genesis'),
    ('Dreamcast'),
    ('iOS'),
    ('Android');

-- These follow IGDB's genre names, so games imported in M3 match existing rows
-- instead of creating near-duplicates. Check them against IGDB when building M3.
INSERT INTO genres (name) VALUES
    ('Adventure'),
    ('Arcade'),
    ('Card & Board Game'),
    ('Fighting'),
    ('Hack and slash/Beat ''em up'),
    ('Indie'),
    ('MOBA'),
    ('Music'),
    ('Pinball'),
    ('Platform'),
    ('Point-and-click'),
    ('Puzzle'),
    ('Quiz/Trivia'),
    ('Racing'),
    ('Real Time Strategy (RTS)'),
    ('Role-playing (RPG)'),
    ('Shooter'),
    ('Simulator'),
    ('Sport'),
    ('Strategy'),
    ('Tactical'),
    ('Turn-based strategy (TBS)'),
    ('Visual Novel');

-- +goose Down
-- These deletes fail if your own data still refers to a seeded row. That is
-- deliberate: rolling back must not silently destroy playthroughs.
DELETE FROM genres;
DELETE FROM platforms;
DELETE FROM users WHERE id = 1;
