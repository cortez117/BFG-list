# BFG — Game Tracking Site: Spec & Roadmap

> Status: M5 complete

## 1. Overview & goals

BFG is a personal site for tracking the video games I play: what I played, on what, when I started and finished, how long it takes to beat, and what I thought of it.

The project has two goals, and they carry equal weight:

1. **A useful tracker.** A list of my games that I can sort and filter, with notes and ratings.
2. **A learning project.** Build a full-stack product with a Go backend and a React frontend, made of multiple services, backed by a relational database, and deployed to AWS.

Because of goal 2, some choices here (microservices from day one, the standard library over frameworks) favor learning over the shortest route.

**Name:** BFG.

## 2. Features

### Core
- **Track playthroughs.** A *playthrough* is one run of one game by one user. It records:
  - the platform it was played on
  - its status: `backlog` · `playing` · `completed` · `dropped`
  - the date started and the date completed
  - a rating from 0 to 10 with one decimal place
  - the time played, which is optional. When it is left empty, a **completed** playthrough is estimated at the game's time to beat; others are not estimated
  - a **notes log**: dated entries added while playing, which can be edited or deleted
  - final thoughts
- **Replays are allowed.** A game can have several playthroughs, for example on a second platform or years later.
- **Browse by year.** The home page shows one year's playthroughs, opening on the current year, with tabs for other years. A playthrough appears under every year it was played:
  - with both dates, every year from the start to the completion
  - still `playing`, every year from the start to the current one
  - with only one date, that date's year
  - with no dates, as most `backlog` entries are, under a **No date** tab
- **Game details** are shared by every playthrough of that game: name, cover art, release year, genres, and time to beat.
- **Accounts.** Anyone can sign up with a username and password, and must log in to see or change anything. The first sign-up takes over the account that existed before login, with its games and playthroughs.
- **Each user has their own games.** A user sees only the games they added. Two users can each have their own copy of the same IGDB game, and editing or deleting one affects only that copy.
- **Add games by searching IGDB.** Type a name, choose a result, and the name, cover, genres, release year and time to beat are filled in.
- **Manual entry and override.** A game can be added by hand without IGDB. Time to beat can always be entered or overridden by hand, for example when IGDB has no data.
- **Stats.** A page with games completed, average rating and time played, a chart of completions per year, and a chart of time per genre that shows recorded and estimated time apart.
- **Clear problems.** Forms show a message beside each bad field, empty pages say what to do next, and a crash on one page leaves the rest of the app usable.

### Sort & filter
The playthrough list can be sorted by:
- genre
- time to beat
- platform
- year started
- year completed
- rating

It can be filtered by genre, platform, status, year started and year completed.

### Later
- Closing or limiting sign-up, login rate limiting, changing a password and deleting an account (around M6)

## 3. Architecture

The system is split into separate services from the start. [ARCHITECTURE.md](ARCHITECTURE.md) has diagrams of the services, the insides of tracker-service and the web app, login, adding a game from IGDB, and the database.

```
 ┌──────────┐   HTTP/JSON    ┌───────────────────┐   HTTP/JSON   ┌───────────────┐   HTTPS   ┌──────────┐
 │  web     │ ─────────────▶ │  tracker-service  │ ────────────▶ │ igdb-service  │ ────────▶ │ IGDB API │
 │ (React)  │   /api/...     │  (Go, public API) │   internal    │ (Go, internal)│           │ + Twitch │
 └──────────┘                └─────────┬─────────┘               └───────────────┘           │  OAuth   │
                                       │ SQL                                                 └──────────┘
                                       ▼
                                ┌──────────────┐
                                │ PostgreSQL   │
                                └──────────────┘
```

| Service | Responsibility | Exposed to |
|---|---|---|
| **web** | React + Vite + TypeScript single-page app. Uses TanStack Query to fetch and cache data. | Browser |
| **tracker-service** | The public REST API. Owns the database. Handles all create, read, update and delete for games, playthroughs, genres and platforms. Calls igdb-service when a search or import needs IGDB data. | web |
| **igdb-service** | Wraps IGDB. Gets and refreshes the Twitch OAuth token, builds IGDB queries, keeps to IGDB's rate limit (4 requests per second), caches results in memory, and maps IGDB's responses to a small, stable data shape. Has no database. | tracker-service only |

**Why split it this way.** IGDB is the one part of the system with its own credentials, rate limits and failure modes. That makes it a natural service boundary. Keeping it separate means tracker-service never deals with Twitch tokens, and a problem with IGDB can't take down the main API.

**Communication.** The services talk over plain HTTP/JSON. Moving the internal tracker → igdb call to gRPC is an optional learning exercise for later.

**Local development.** `docker compose up` starts Postgres, both Go services and the Vite dev server. The Vite dev server forwards `/api` requests to tracker-service, so the browser only ever talks to one origin.

**Configuration** comes from environment variables, with a `.env` file for local development. That file is git-ignored.

| Variable | Used by |
|---|---|
| `DATABASE_URL` | tracker |
| `IGDB_SERVICE_URL` | tracker |
| `TWITCH_CLIENT_ID`, `TWITCH_CLIENT_SECRET` | igdb |
| `PORT` | both |

## 4. Data model (PostgreSQL)

The data is split in two:
- **Facts about a game** are the same for everyone. They live in `games`, `genres` and `platforms`.
- **Facts about my experience of a game** belong to me. They live in `playthroughs`.

This replaces the original design, which put dates, rating and notes on the `games` table.

- A user has many games, many playthroughs and many sessions.
- A game has many playthroughs, and many genres (through `game_genres`).
- A playthrough has one platform and many notes.

[ARCHITECTURE.md](ARCHITECTURE.md#6-the-database) draws these as a diagram.

```sql
CREATE TABLE users (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username       TEXT NOT NULL UNIQUE,
    password_hash  TEXT,                      -- bcrypt; NULL until the account has a password
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- Also UNIQUE (lower(username)), so "Ada" and "ada" cannot both exist.
-- A seed migration inserts user id 1 with no password. The first person to sign up
-- takes that account over (the username and password are written onto it), so the
-- games and playthroughs entered before accounts existed are theirs.

CREATE TABLE sessions (
    token_hash  BYTEA PRIMARY KEY,            -- SHA-256 of the token in the browser's cookie
    user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at  TIMESTAMPTZ NOT NULL          -- 30 days after login
);

CREATE TABLE games (
    id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id               BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    igdb_id               BIGINT,                 -- NULL for manually entered games; unique per user
    name                  TEXT NOT NULL,
    cover_url             TEXT,
    release_year          SMALLINT,
    time_to_beat_minutes  INTEGER CHECK (time_to_beat_minutes > 0),
    time_to_beat_source   TEXT CHECK (time_to_beat_source IN ('igdb', 'manual')),
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, igdb_id),
    UNIQUE (id, user_id)    -- lets playthroughs point at a game and its owner together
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
    name  TEXT NOT NULL UNIQUE            -- e.g. "PC", "PlayStation 5", "Nintendo Switch"
);

CREATE TABLE playthroughs (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id         BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    game_id         BIGINT NOT NULL,
    platform_id     BIGINT REFERENCES platforms(id),
    status          TEXT NOT NULL DEFAULT 'backlog'
                    CHECK (status IN ('backlog', 'playing', 'completed', 'dropped')),
    started_on      DATE,
    completed_on    DATE CHECK (completed_on IS NULL OR started_on IS NULL OR completed_on >= started_on),
    rating          NUMERIC(3,1) CHECK (rating >= 0 AND rating <= 10),
    final_thoughts  TEXT,
    minutes_played  INTEGER CHECK (minutes_played > 0),  -- NULL means not recorded
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (game_id, user_id) REFERENCES games(id, user_id) ON DELETE CASCADE
);

CREATE INDEX ON playthroughs (user_id);
CREATE INDEX ON playthroughs (game_id);

CREATE TABLE playthrough_notes (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    playthrough_id  BIGINT NOT NULL REFERENCES playthroughs(id) ON DELETE CASCADE,
    noted_at        TIMESTAMPTZ NOT NULL DEFAULT now(),  -- the entry's date; editable, so past sessions can be logged
    body            TEXT NOT NULL CHECK (length(body) > 0),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX ON playthrough_notes (playthrough_id, noted_at);
```

**Design notes**
- **Genres and platforms are tables, not enums.** New values can be added without a schema migration, and a game can have many genres.
- **Platform belongs to the playthrough, not the game.** A game comes out on many platforms, but each run is played on one.
- **Time to beat is stored as whole minutes**, which makes it easy to sort and compare. The `time_to_beat_source` column records whether the value came from IGDB or was entered by hand, so a refresh from IGDB never overwrites a manual value.
- **Notes are a separate table** so each entry has its own date and can be edited or deleted on its own. `noted_at` is set by default but can be changed, so notes from a past session can be backdated. Deleting a playthrough deletes its notes.
- **Deleting a game deletes its playthroughs** and their notes, so a game can always be removed.
- **Games belong to one user.** `UNIQUE (user_id, igdb_id)` lets each user add a given IGDB game once, and `UNIQUE (id, user_id)` lets `playthroughs` use a foreign key on `(game_id, user_id)`, so the database itself refuses a playthrough of another user's game. Genres and platforms stay shared lists.
- **Ratings use `NUMERIC(3,1)`**, so values like 8.5 are stored exactly, with no floating-point rounding.
- **"Year started" and "year completed" are worked out from the dates** with `EXTRACT(YEAR FROM ...)` rather than stored separately.
- **The two "relations" in the original notes are both answered by `playthroughs`.** "Which users played a game?" and "which games has a user played?" are both simple joins through it.

## 5. REST API

### tracker-service (public, prefix `/api`)

**Playthroughs**

| Method & path | Purpose |
|---|---|
| `GET /api/playthroughs` | List the current user's playthroughs, with the game embedded and a `notes_count` (no note bodies) |
| `POST /api/playthroughs` | Create a playthrough. Takes a `game_id` for an existing game, or an `igdb_id` to import the game first |
| `GET /api/playthroughs/{id}` | Get one playthrough, including its full notes log |
| `PATCH /api/playthroughs/{id}` | Update some fields, such as status, dates, rating or final thoughts |
| `DELETE /api/playthroughs/{id}` | Delete a playthrough and its notes |

The body for `POST /api/playthroughs` is shown below. One of `game_id` or `igdb_id` is required, and `status` defaults to `backlog`. `PATCH` takes any subset of the same fields: a field that is left out stays as it is, and `null` clears an optional one. Changing `game_id` moves the playthrough, with its notes, to another game.

```json
{ "game_id": 7, "platform_id": 3, "status": "completed", "started_on": "2026-09-01", "completed_on": "2026-10-15", "rating": 9.0, "final_thoughts": "Best of the year.", "minutes_played": 2700 }
```

A response has both `minutes_played`, which is what was recorded, and `estimated_minutes_played`, which the API fills in only when nothing was recorded and an estimate applies.

**Playthrough notes**

| Method & path | Purpose |
|---|---|
| `GET /api/playthroughs/{id}/notes` | List a playthrough's notes, oldest first (`?order=desc` for newest first) |
| `POST /api/playthroughs/{id}/notes` | Add a note: `{ "body": "...", "noted_at"?: "2026-11-20T21:00:00Z" }`. `noted_at` defaults to now |
| `PATCH /api/playthroughs/{id}/notes/{noteId}` | Edit a note's text or date |
| `DELETE /api/playthroughs/{id}/notes/{noteId}` | Delete a note |

A note's `body` is required and holds up to 10,000 characters. `noted_at` is a date and time with a time zone, and responses give it in UTC. `PATCH` takes either field or both.

Query parameters for `GET /api/playthroughs`, for example `?status=completed&sort=rating&order=desc`:
- `sort` is one of `rating`, `time_to_beat`, `started_on`, `completed_on`, `name`, `platform` or `genre`. Without it the newest entry comes first
- `order` is `asc` or `desc`. It defaults to `asc` when `sort` is given and `desc` otherwise
- `genre` (genre id), `platform` (platform id) and `status` filter the list, and each can be repeated
- `started_year` and `completed_year` filter by year, one value each
- Repeated values of one filter are alternatives, while different filters must all match
- Playthroughs with nothing to sort by (no rating, say) come last in both directions. Ties are ordered by game name. A game with several genres sorts by the first one alphabetically
- An unknown parameter or a bad value is a 400 error

**Games**

| Method & path | Purpose |
|---|---|
| `GET /api/games` | List the current user's games |
| `POST /api/games` | Add a game by hand, or import one by sending only `{ "igdb_id": 119133 }` (201, or 200 with the existing game if it was imported before) |
| `GET /api/games/{id}` | Get one game |
| `PATCH /api/games/{id}` | Edit a game, such as a manual time-to-beat value (this sets the source to `manual`) |
| `DELETE /api/games/{id}` | Delete a game, along with its playthroughs and their notes |
| `GET /api/games/search?q=` | Search IGDB through igdb-service. Each result has a `game_id` if the current user already has it, and `null` otherwise |

An import takes the name, cover, release year, genres and time to beat from IGDB. If IGDB can't be reached, searching and importing answer 502 and everything else keeps working.

The body for adding by hand is shown below. Only `name` is required. `PATCH` takes any subset of the same fields: a field that is left out stays as it is, `null` clears it, and `genre_ids` replaces the whole list.

```json
{ "name": "Example Game", "cover_url": "https://example.com/cover.jpg", "release_year": 2025, "time_to_beat_minutes": 2400, "genre_ids": [1, 16] }
```

**Lookups**

| Method & path | Purpose |
|---|---|
| `GET /api/genres` | List genres |
| `GET /api/platforms` | List platforms |

**Stats**

| Method & path | Purpose |
|---|---|
| `GET /api/stats` | Figures over all of the current user's playthroughs |

```json
{
  "completed": { "total": 12, "by_year": [{ "year": 2025, "count": 7 }, { "year": 2026, "count": 4 }], "undated": 1 },
  "ratings": { "average": 7.85, "count": 10 },
  "time_played": {
    "total": { "minutes": 24000, "estimated_minutes": 9000 },
    "uncounted_completed": 2,
    "by_genre": [{ "genre": { "id": 16, "name": "Role-playing (RPG)" }, "minutes": 15000, "estimated_minutes": 6000 }]
  }
}
```

- `completed` counts completed playthroughs, so a replay counts again. `undated` ones have no completion date.
- `ratings` covers every rated playthrough, whatever its status. `average` is `null` when there are none.
- `time_played` adds up recorded times and, for completed playthroughs without one, the estimate. `estimated_minutes` is the part that is estimated. `uncounted_completed` had neither.
- `by_genre` is ordered by most time. A game with several genres counts in each, so the genres can add up to more than the total. A `null` genre, last, stands for games with none.

**Health**

| Method & path | Purpose |
|---|---|
| `GET /health` | Health check |

**Accounts and login.** Logging in uses sessions: the server makes a random token, stores only its hash, and sends the token in an `HttpOnly`, `SameSite=Lax` cookie named `bfg_session` (also `Secure` behind HTTPS). A session lasts 30 days.

| Method & path | Purpose |
|---|---|
| `POST /api/users` | Sign up with `{ "username", "password" }`. Answers 201 with the user and logs in. The first sign-up takes over the seeded account |
| `GET /api/users/me` | Who is logged in: `{ "id", "username" }`. 401 if nobody is |
| `POST /api/session` | Log in with `{ "username", "password" }`. Answers 201 with the user and sets the cookie |
| `DELETE /api/session` | Log out. Always 204 |

A username is 3 to 30 letters, digits, dots, dashes or underscores, and is unique ignoring capitals (409 if taken). A password is 8 to 72 bytes, the most bcrypt reads. A failed login is always 401 "wrong username or password", whether or not the username exists. Changing a password and deleting an account are not built yet.

**Everything else needs a login.** Every route in the tables above, apart from `/health` and the four account routes, answers 401 `unauthorized` without a valid session cookie, and each one acts only on the logged-in user's own data. That includes the genre and platform lists and IGDB search, which spends API quota. Sign-up stays open: this app is run locally for now, and a closed or invite-only sign-up is a question for M6.

This replaces the original notes' `/api/user` and `/api/users` paths, and the user DELETE that pointed at `/api/games/{id}`.

**Example: a playthrough response** (`GET /api/playthroughs/{id}`; the list endpoint returns `notes_count` instead of `notes`)
```json
{
  "id": 42,
  "status": "completed",
  "platform": { "id": 3, "name": "PlayStation 5" },
  "started_on": "2026-09-01",
  "completed_on": "2026-10-15",
  "rating": 9.0,
  "minutes_played": null,
  "estimated_minutes_played": 2400,
  "notes": [
    { "id": 101, "noted_at": "2026-09-03T21:10:00Z", "body": "Combat clicked after the second boss." },
    { "id": 102, "noted_at": "2026-09-20T22:45:00Z", "body": "Act 2 drags a little." }
  ],
  "final_thoughts": "Best of the year.",
  "game": {
    "id": 7,
    "igdb_id": 119133,
    "name": "Example Game",
    "cover_url": "https://images.igdb.com/igdb/image/upload/t_cover_big/abc123.jpg",
    "release_year": 2025,
    "genres": [{ "id": 1, "name": "RPG" }],
    "time_to_beat_minutes": 2400,
    "time_to_beat_source": "igdb"
  }
}
```

**Errors.** Every error uses the same format and a matching HTTP status: 400 for bad input, 401 when not logged in, 404 when something isn't found, 409 for a conflict, and 502 when IGDB fails upstream.
```json
{ "error": { "code": "not_found", "message": "playthrough 42 not found" } }
```

### igdb-service (internal only)

| Method & path | Returns |
|---|---|
| `GET /search?q=&limit=10` | `[{ igdb_id, name, release_year, cover_url }]` |
| `GET /games/{igdbId}` | `{ igdb_id, name, release_year, cover_url, genres: [name], platforms: [name], time_to_beat_minutes \| null }` |
| `GET /health` | Health check |

**IGDB implementation notes.** Checked against the real API while building M3.
- **Getting a token:** use Twitch's client-credentials flow, `POST https://id.twitch.tv/oauth2/token`. Cache the token and refresh it before it expires.
- **Making queries:** send `POST https://api.igdb.com/v4/<endpoint>` with headers `Client-ID` and `Authorization: Bearer <token>`. The request body is an Apicalypse query, for example `search "zelda"; fields name,cover.image_id,first_release_date; limit 10;`.
- **Search results** leave out special editions, mods and updates, which otherwise crowd out (and can outrank) the game itself. DLC and expansions stay, since they can be tracked as playthroughs of their own.
- **Time to beat** comes from the `game_time_to_beats` endpoint. Its values are in seconds, so convert them to minutes. Use the "normally" value, and return `null` when it's missing; the user can then enter the value by hand.
- **Cover image URLs** follow the pattern `https://images.igdb.com/igdb/image/upload/t_cover_big/{image_id}.jpg`.
- **Rate limit:** 4 requests per second. Enforce it with a token bucket using `golang.org/x/time/rate`.

## 6. Tech choices

| Area | Choice | Why (learning-focused) |
|---|---|---|
| Go HTTP | Standard library `net/http` (Go 1.22+ path patterns such as `GET /api/games/{id}`) | Learn how HTTP works in Go without a framework |
| DB driver | `pgx` | The standard Postgres driver for Go |
| Queries | `sqlc` | You write real SQL and get type-safe Go code generated from it |
| Migrations | `goose` | Simple SQL-file migrations |
| Logging | `log/slog` | Structured logging, built into the standard library |
| Testing | `testing` + `httptest`, plus a real Postgres in Docker for database tests | Test against the real thing |
| Database | PostgreSQL 17 | Full-featured relational database, available on AWS RDS |
| Frontend | React + Vite + TypeScript | Fast development loop, with types that mirror the API |
| Data fetching | TanStack Query | Handles caching, loading and error states |
| Routing (web) | React Router | Standard choice |
| Styling | Tailwind CSS | Style components with small classes in the markup |
| Web testing | Vitest + React Testing Library | Test pages the way a person uses them |
| Local orchestration | Docker Compose | Runs all services together with one command |

## 7. Repo layout

```
BFG/
├── docs/SPEC.md              # this file
├── docker-compose.yml
├── .env.example
├── services/
│   ├── tracker/
│   │   ├── cmd/tracker/main.go
│   │   ├── internal/{api,store,igdbclient}/
│   │   ├── migrations/
│   │   ├── queries/          # sqlc input
│   │   └── go.mod
│   └── igdb/
│       ├── cmd/igdb/main.go
│       ├── internal/{api,igdb,cache}/
│       └── go.mod
└── web/
    ├── src/
    └── package.json
```

Each service has its own `go.mod`, so the services stay independent the way separate deployments would be. A `go.work` file at the root makes it convenient to edit both together locally.

## 8. Roadmap

Each milestone ends with a **done when** check. That check is how the milestone gets verified.

| # | Milestone | Scope | Done when |
|---|---|---|---|
| **M0** | Setup | Git repo, folder layout, `docker-compose.yml` with Postgres, both Go services starting up, Vite app created | `docker compose up` starts everything. Both services return 200 from `/health`, and the React page loads |
| **M1** | Tracker CRUD | Migrations and seed data (user 1, common platforms and genres), sqlc queries, game, playthrough and notes endpoints with manual entry only, sort and filter, the error format, handler tests | Every endpoint works with `curl`, including sort and filter, and `go test ./...` passes |
| **M2** | React UI | A playthrough list shown a year at a time, with sort and filter controls, pages to add, edit and delete games, a form to add and edit playthroughs (game chosen by hand), a playthrough detail page with the notes log (add, edit, delete entries), delete, and loading and error states | You can enter, edit, sort and delete real games entirely from the browser |
| **M3** | igdb-service | Twitch token handling, search and details endpoints, caching, rate limiting. Tracker's search endpoint and import by `igdb_id`. A search-to-add flow in the UI with covers. Manual time-to-beat override | Searching a title and choosing a result adds it with a cover, genres and time to beat (or prompts for one). When igdb-service is down, the rest of the app still works |
| **M4** | Polish & stats | Input validation on both sides, empty states, a stats page (completed per year, average rating, time per genre) | Bad input shows a clear message, and the stats page matches the data |
| **M5** | Multi-user | Sign-up and login with sessions, scoping every query to the logged-in user, login and sign-up pages. No API gateway: tracker-service is still the only public service | Two accounts see separate lists, and requests without login are rejected |
| **M6** | Deploy to AWS | Container images pushed to ECR, services on ECS Fargate (or one EC2 or Lightsail instance to keep costs low), RDS Postgres, the web app on S3 + CloudFront, secrets in SSM or Secrets Manager | The site is live at a public URL, with the IGDB secret kept out of the repo |

## 9. Decisions

| Question | Decision (2026-11-24) |
|---|---|
| Name | **BFG** |
| Rating scale | **0–10 with one decimal** (`NUMERIC(3,1)`) |
| Notes while playing | **A log of dated entries** (`playthrough_notes` table) |
| Auth (sessions vs JWT) | **Sessions** (decided 2026-12). A random token in an `HttpOnly` cookie, with only its hash stored, so a login can be ended on the server at once. JWTs cannot be revoked without extra storage, and this app has one backend and one web app |
| AWS hosting | See the cost estimate below; decide at M6 |

### AWS cost estimate (for M6)

Rough monthly figures for us-east-1 with very low traffic. AWS prices change, so check the [AWS Pricing Calculator](https://calculator.aws/) before deploying.

**Option A: Fargate setup, about $55–70 per month**

| Item | Approx. / month |
|---|---|
| 2 Fargate tasks (0.25 vCPU, 0.5 GB each, running all the time) | ~$18 |
| Application Load Balancer (fixed hourly charge plus a small usage charge) | ~$18–22 |
| RDS Postgres `db.t4g.micro` + 20 GB storage | ~$14–16 |
| Public IPv4 addresses (~$3.65 each; the load balancer uses 2 and each task uses 1) | ~$7–15 |
| ECR, CloudWatch Logs, Secrets Manager, S3 + CloudFront for the web app | ~$1–5 |

- **Watch out for NAT Gateways.** The default "private subnets" setup adds one, which costs about **$33 per month plus data**. Put tasks in public subnets, locked down with security groups, to avoid it.
- **Free tier.** New AWS accounts get free-tier credits that would cover this for a while. Check the current terms.

**Option B: one small instance, about $7–17 per month**

All the services and Postgres run together with Docker Compose on one machine, the same way they run locally.

| Option | Approx. / month |
|---|---|
| Lightsail instance with 1 GB RAM (IPv4 and storage included) | ~$7 |
| Lightsail instance with 2 GB RAM (more breathing room) | ~$12 |
| EC2 `t4g.small` + public IPv4 + 20 GB disk | ~$17 |

- **What you trade away:** you handle Postgres backups yourself (for example, a nightly `pg_dump` to S3), there's no automatic failover, and you don't get practice with ECS, the load balancer or RDS.
- **Memory:** 1 GB is enough at this scale. The Go services use very little memory, and Postgres is the largest user.

**Recommendation:** run BFG day to day on Option B. As a learning exercise, deploy Option A for a few days, then tear it down with `terraform destroy` or by deleting the CloudFormation stack. At about $2 per day, that costs only a few dollars. Either way, set an **AWS Budgets alert**, for example at $20, before creating anything.
