# BFG

A personal video game tracker, built to learn full-stack development with Go and React.

- Spec and roadmap: [docs/SPEC.md](docs/SPEC.md)
- Architecture diagrams: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)

## Run it locally

Requires Docker Desktop (running).

```sh
cp .env.example .env      # optional, but needed for IGDB search (see below)
docker compose up --build
```

| What | URL |
|---|---|
| Web app | http://localhost:5173 |
| tracker-service health | http://localhost:8080/health |
| igdb-service health | http://localhost:8081/health |

Stop with `Ctrl+C`; `docker compose down` removes the containers (add `-v` to also delete the database volume).

Saved changes to the web app appear in the browser straight away. After adding or updating an npm
package, run `docker compose up --build -V`, because `-V` replaces the container's old packages.

## Your account

The app asks you to log in. On a fresh database the first **Sign up** takes over the account that
existed before logins, with all its games and playthroughs, so make that one yours before anyone
else signs up. Later sign-ups get separate accounts with their own games. Sign-up is open to anyone
who can reach the app, which is fine locally.

## IGDB search

Searching for games needs free credentials from Twitch, which owns IGDB:

1. Turn on two-factor authentication for your Twitch account.
2. At https://dev.twitch.tv/console/apps, register an application with the redirect URL
   `http://localhost` and the client type "Confidential".
3. Put its client ID and a new client secret in `.env` as `TWITCH_CLIENT_ID` and
   `TWITCH_CLIENT_SECRET`, then run `docker compose up -d`.

Without them the app still works, and games can be added by hand. To check the credentials and the
real IGDB (ordinary test runs use fakes):

```sh
docker compose run --rm -e TWITCH_LIVE=1 igdb-test
```

## Run without Docker

tracker-service needs Postgres. The easiest way is to run just that part in Docker:
`docker compose up -d postgres`. Then, each in its own terminal:

```sh
# tracker-service on :8080
cd services/tracker && DATABASE_URL="postgres://bfg:bfg@localhost:5433/bfg?sslmode=disable" go run ./cmd/tracker

# igdb-service on :8081 (set TWITCH_CLIENT_ID and TWITCH_CLIENT_SECRET first; it does not read .env)
cd services/igdb && go run ./cmd/igdb

# web app on :5173, forwards /api and /health to :8080
cd web && npm install && npm run dev
```

The commands use shell syntax (Git Bash). In PowerShell, set the variable first with `$env:DATABASE_URL = "..."`.

tracker-service applies any new database migrations each time it starts.

## Database code

The SQL lives in `services/tracker/queries/`, and `sqlc` generates Go from it into
`services/tracker/internal/store/sqlc/`. Don't edit the generated files. After changing a query or
adding a migration, regenerate them and commit the result:

```sh
docker compose run --rm sqlc
```

## Tests

Tests run in Docker, so they need nothing but Docker Desktop:

```sh
docker compose run --rm tracker-test     # starts Postgres if needed
docker compose run --rm igdb-test
docker compose run --rm --no-deps web npm test
```

To pass other options to Go, give the whole command, for example
`docker compose run --rm tracker-test go test -count=1 -v ./...`.

Each database test creates and drops its own temporary database.

GitHub Actions runs these tests on every pull request and on `main`, along with formatting, `go vet`,
a check that the database code is up to date, and a lint and build of the web app. See
[checks.yml](.github/workflows/checks.yml).

Where Windows allows it, `go test ./...` inside a service folder also works. Windows Smart App
Control blocks the unsigned test programs that Go builds, which is why Docker is the default here.
