# BFG

A personal video game tracker, built to learn full-stack development with Go and React.

- Spec and roadmap: [docs/SPEC.md](docs/SPEC.md)
- Original notes: [BFG-Requirements](BFG-Requirements)

## Run it locally

Requires Docker Desktop (running).

```sh
cp .env.example .env      # optional; defaults work without it
docker compose up --build
```

| What | URL |
|---|---|
| Web app | http://localhost:5173 |
| tracker-service health | http://localhost:8080/health |
| igdb-service health | http://localhost:8081/health |

Stop with `Ctrl+C`; `docker compose down` removes the containers (add `-v` to also delete the database volume).

## Run without Docker

```sh
cd services/tracker && go run ./cmd/tracker     # :8080
cd services/igdb    && go run ./cmd/igdb        # :8081
cd web && npm install && npm run dev            # :5173, proxies /api and /health to :8080
```

Tests: `go test ./...` inside each service folder.
