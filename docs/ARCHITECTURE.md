# BFG — Architecture diagrams

Pictures of how the pieces fit together. [SPEC.md](SPEC.md) has the detail behind each one: the
API tables, the schema, and why things are built this way. The diagrams are written in
[Mermaid](https://mermaid.js.org/), so GitHub draws them and they stay editable as text.

1. [The services](#1-the-services)
2. [Inside tracker-service](#2-inside-tracker-service)
3. [Inside the web app](#3-inside-the-web-app)
4. [Signing up, logging in and logging out](#4-signing-up-logging-in-and-logging-out)
5. [Adding a game from IGDB](#5-adding-a-game-from-igdb)
6. [The database](#6-the-database)

## 1. The services

Three programs and a database. Only tracker-service talks to the database, and only igdb-service
talks to IGDB, so each outside dependency has exactly one owner.

```mermaid
flowchart LR
    browser["Browser"]

    subgraph local["docker compose"]
        web["<b>web</b><br/>React app, served by Vite<br/>:5173"]
        tracker["<b>tracker-service</b><br/>Go, the public API<br/>:8080"]
        igdb["<b>igdb-service</b><br/>Go, internal only<br/>:8081<br/>token, rate limit, cache"]
        db[("<b>PostgreSQL</b><br/>:5432")]
    end

    subgraph outside["Outside"]
        twitch["Twitch OAuth"]
        igdbapi["IGDB API"]
    end

    browser -->|"page and /api/... calls"| web
    web -->|"forwards /api/... and /health"| tracker
    tracker -->|"SQL"| db
    tracker -->|"HTTP/JSON<br/>search, game details"| igdb
    igdb -->|"client credentials"| twitch
    igdb -->|"Apicalypse queries"| igdbapi
```

The browser only ever talks to one address. In development, Vite forwards `/api` to
tracker-service. A problem at IGDB stops search and import only; everything else keeps working,
because tracker-service never depends on igdb-service for the data it already holds.

## 2. Inside tracker-service

Every request passes through the same wrappers, from the outside in. The routes for a user's data
are wrapped once more by `requireLogin`, which finds the user from the session cookie.

```mermaid
flowchart TD
    req(["HTTP request"]) --> log["logRequests<br/>one log line per request"]
    log --> rec["recoverPanics<br/>a crash becomes a 500"]
    rec --> routing["jsonRoutingErrors<br/>404 and 405 in the API's error format"]
    routing --> mux{"ServeMux<br/>route by method and path"}

    mux -->|"/health"| health["health"]
    mux -->|"sign up, log in, log out, me"| accounts["account handlers"]
    mux -->|"everything else"| login{"requireLogin<br/>valid session cookie?"}
    login -->|"no"| r401(["401 unauthorized"])
    login -->|"yes: user id put on the request"| handlers["playthroughs, notes, games,<br/>genres, platforms, stats, IGDB search"]

    accounts --> auth["auth package<br/>bcrypt passwords, session tokens"]
    handlers --> store["store package<br/>one method per operation,<br/>always given the user's id"]
    accounts --> store
    store --> sqlc["sqlc-generated queries<br/>SQL checked at generation time"]
    sqlc --> pgx["pgx connection pool"]
    pgx --> pg[("PostgreSQL")]
    handlers -->|"search and import only"| client["igdbservice client"]
    client --> igdbsvc["igdb-service"]
```

The handlers know HTTP and nothing about SQL. The store knows SQL and nothing about HTTP. That
split is why the handlers can be tested against a real database through the router, and the
store's rules (such as one user never reaching another's games) hold even if a handler forgets.

## 3. Inside the web app

Providers at the top make the data cache and the router available everywhere. Pages never call
`fetch` themselves: they use hooks from `src/api/`, which share one cache.

```mermaid
flowchart TD
    main["main.tsx"] --> qcp["QueryClientProvider<br/>the data cache, created once"]
    qcp --> router["BrowserRouter"]
    router --> app["App<br/>which page for which address"]

    app --> guest["RedirectIfLoggedIn"]
    guest --> loginpages["LogInPage, SignUpPage"]

    app --> gate{"RequireLogin<br/>asks the cache who is logged in"}
    gate -->|"nobody"| tologin(["go to /login"])
    gate -->|"someone"| layout["Layout<br/>header, user name, Log out"]
    layout --> pages["PlaythroughsPage, PlaythroughPage,<br/>GamesPage, StatsPage,<br/>new and edit pages"]

    pages --> forms["forms and parts<br/>GameForm, PlaythroughForm,<br/>IgdbSearch, BarTable"]
    pages --> hooks["src/api/*.ts<br/>queries and mutations"]
    loginpages --> hooks
    layout --> hooks
    hooks --> cache[("TanStack Query cache")]
    hooks --> request["request()<br/>turns every failure into an ApiError"]
    request --> api(["/api/..."])

    api -.->|"any 401: forget the user"| cache
```

The cache is also where "who is logged in" lives. Logging in, logging out, or a 401 from any
request sets it and clears every other cached answer, which sends the person to the login page and
makes sure the next user never sees the last one's data.

## 4. Signing up, logging in and logging out

The browser keeps only a random token in an `HttpOnly` cookie. The database keeps only its hash, so
a copy of the `sessions` table cannot be used to log in.

```mermaid
sequenceDiagram
    actor Person
    participant Web as web app
    participant API as tracker-service
    participant DB as PostgreSQL

    Note over Person,DB: Sign up
    Person->>Web: username and password
    Web->>Web: check the limits first
    Web->>API: POST /api/users
    API->>API: hash the password (bcrypt)
    API->>DB: claim seeded user 1 if it has no password,<br/>otherwise insert a new user
    API->>DB: store SHA-256 of a new random token
    API-->>Web: 201 and Set-Cookie bfg_session (HttpOnly, SameSite=Lax)
    Web->>Web: remember the user, clear the cache, open the home page

    Note over Person,DB: An ordinary request
    Web->>API: GET /api/games (the browser adds the cookie)
    API->>DB: find an unexpired session by the token's hash
    alt a session was found
        API->>DB: the games of that user only
        API-->>Web: 200 and the games
    else none, or expired
        API-->>Web: 401 unauthorized
        Web->>Web: forget the user and go to /login
    end

    Note over Person,DB: Log in (the same, with a password check instead of the insert)
    Web->>API: POST /api/session
    API->>DB: find the user and compare the bcrypt hash
    API-->>Web: 201 and a new cookie, or always the same 401<br/>"wrong username or password"

    Note over Person,DB: Log out
    Web->>API: DELETE /api/session
    API->>DB: delete the session row
    API-->>Web: 204 and the cookie cleared
```

## 5. Adding a game from IGDB

Search and import are two requests. igdb-service remembers recent answers and keeps to IGDB's
limit of four requests a second, so repeating a search costs nothing.

```mermaid
sequenceDiagram
    actor Person
    participant Web as web app
    participant API as tracker-service
    participant DB as PostgreSQL
    participant IGDB as igdb-service
    participant Ext as Twitch and IGDB

    Note over Person,Ext: Search
    Person->>Web: types a title
    Web->>API: GET /api/games/search?q=zelda
    API->>IGDB: GET /search?q=zelda
    alt not cached
        IGDB->>Ext: get a token if needed, then query IGDB (rate limited)
        Ext-->>IGDB: matches
    end
    IGDB-->>API: id, name, year, cover
    API->>DB: which of these does this user already have?
    API-->>Web: results, each with game_id or null

    Note over Person,Ext: Add
    Person->>Web: chooses a result
    Web->>API: POST /api/games {igdb_id}
    API->>DB: does this user have it already?
    alt already added
        API-->>Web: 200 and their existing game
    else new
        API->>IGDB: GET /games/{id}
        IGDB-->>API: details, genres, time to beat
        API->>DB: in one transaction: add missing genres,<br/>insert the game, link the genres
        API-->>Web: 201 and the game
    end
    opt IGDB has no time to beat
        Web->>Person: open the edit page, asking for it
    end
```

If igdb-service is down, search answers 502 with a clear message. Adding a game by hand, and a game
the user already has, never need it.

## 6. The database

Everything a user owns hangs off `users`. A playthrough points at a game and its owner together,
so the database refuses a playthrough of someone else's game. Genres and platforms are shared lists.

```mermaid
erDiagram
    users ||--o{ sessions : "logs in with"
    users ||--o{ games : owns
    users ||--o{ playthroughs : owns
    games ||--o{ playthroughs : "played as"
    games ||--o{ game_genres : has
    genres ||--o{ game_genres : "is in"
    platforms ||--o{ playthroughs : "played on"
    playthroughs ||--o{ playthrough_notes : "has log of"

    users {
        bigint id PK
        text username "unique ignoring capitals"
        text password_hash "bcrypt, null until claimed"
    }
    sessions {
        bytea token_hash PK "SHA-256 of the cookie token"
        bigint user_id FK
        timestamptz expires_at
    }
    games {
        bigint id PK
        bigint user_id FK
        bigint igdb_id "null if added by hand, unique per user"
        text name
        int time_to_beat_minutes
        text time_to_beat_source "igdb or manual"
    }
    genres {
        bigint id PK
        text name
    }
    game_genres {
        bigint game_id PK, FK
        bigint genre_id PK, FK
    }
    platforms {
        bigint id PK
        text name
    }
    playthroughs {
        bigint id PK
        bigint user_id FK
        bigint game_id FK "with user_id, must be the same owner"
        bigint platform_id FK
        text status "backlog playing completed dropped"
        date started_on
        date completed_on
        numeric rating "0 to 10, one decimal"
        int minutes_played "null if not recorded"
    }
    playthrough_notes {
        bigint id PK
        bigint playthrough_id FK
        timestamptz noted_at "editable, so past sessions can be logged"
        text body
    }
```
