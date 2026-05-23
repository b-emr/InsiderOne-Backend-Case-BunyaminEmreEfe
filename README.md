# Insider One Backend Case — Football League Simulation

Go backend for a 4-team football league simulation with REST API, PostgreSQL persistence, and Monte Carlo championship predictions after week 4.

## Requirements

- Go 1.26+
- Docker & Docker Compose
- `psql` (for migrations)
- [Postman](https://www.postman.com/) or `curl` for API exploration

## Setup

```bash
# 1. Environment variables
cp .env.example .env
set -a && source .env && set +a

# 2. Start PostgreSQL (host port 5433)
docker compose up -d

# 3. Database URL (local default)
export DATABASE_URL="postgres://league:league@localhost:5433/league?sslmode=disable"

# 4. Run migrations
make migrate

# 5. Build and run API
make run
```

Open **http://localhost:8080** to use the UI.

The application reads configuration from the process environment (`HTTP_ADDR`, `DATABASE_URL`). It does not load `.env` automatically — export variables into your shell or configure your IDE.

Verify the server:

```bash
curl http://localhost:8080/health
```

## API endpoints (v1)

Base URL: `http://localhost:8080`

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Liveness check |
| POST | `/api/v1/league/reset` | Reset league, results, and state |
| GET | `/api/v1/league/state` | **Frontend aggregate:** standings, week matches, predictions, champion |
| GET | `/api/v1/league/table` | League standings |
| POST | `/api/v1/league/play-next-week` | Simulate the next unplayed week |
| POST | `/api/v1/league/play-all` | Simulate all remaining weeks |
| GET | `/api/v1/matches` | List all matches |
| GET | `/api/v1/weeks` | List week numbers with fixtures |
| GET | `/api/v1/weeks/{week}/matches` | Matches for a week |
| PUT | `/api/v1/matches/{id}` | Edit a match result |
| GET | `/api/v1/predictions` | Championship probabilities (after week 4) |

## Sample `curl` commands

```bash
export BASE_URL="http://localhost:8080"

# Health
curl "$BASE_URL/health"

# Reset league (clears results, resets state, ensures fixtures)
curl -X POST "$BASE_URL/api/v1/league/reset"

# Standings
curl "$BASE_URL/api/v1/league/table"

# Full UI state (table + current week matches + predictions + champion)
curl "$BASE_URL/api/v1/league/state"

# Play one week
curl -X POST "$BASE_URL/api/v1/league/play-next-week"

# Play all remaining weeks
curl -X POST "$BASE_URL/api/v1/league/play-all"

# Matches
curl "$BASE_URL/api/v1/matches"
curl "$BASE_URL/api/v1/weeks"
curl "$BASE_URL/api/v1/weeks/1/matches"

# Edit result (match id from GET /matches)
curl -X PUT "$BASE_URL/api/v1/matches/1" \
  -H "Content-Type: application/json" \
  -d '{"home_goals": 2, "away_goals": 1}'

# Predictions (requires completed_weeks >= 4 in league_state)
curl "$BASE_URL/api/v1/predictions"
```

Typical flow: `reset` → `play-next-week` (repeat) or `play-all` → `table` → after four weeks complete, `predictions`.

## Architecture

Layered design with dependency injection from `cmd/api/main.go`:

| Layer | Package | Responsibility |
|-------|---------|----------------|
| **Domain** | `internal/domain` | Models, standings calculation, pure business rules |
| **Repository** | `internal/repository`, `internal/repository/postgres` | Persistence interfaces and PostgreSQL implementations |
| **Service** | `internal/service` | League, match, and prediction orchestration |
| **Simulation** | `internal/simulation` | Strength-based, seeded match outcome generator |
| **HTTP** | `internal/http`, `internal/http/v1`, `internal/http/handler` | Router, routes, thin handlers (no business logic) |

Request flow: **HTTP handler → service → repository → PostgreSQL**. Standings and predictions are computed in domain/service layers from stored match data.

See [docs/architecture.md](docs/architecture.md) for more detail. A planned browser UI is described in [docs/ui-roadmap.md](docs/ui-roadmap.md). Phase 1 static shell is served at `/` from `web/static/`.

## SQL schema and queries

Migrations live in `migrations/`. Apply with `make migrate` (uses `DATABASE_URL`).

See [docs/sql.md](docs/sql.md) for table overview and useful `psql` queries.

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `HTTP_ADDR` | `:8080` | API listen address |
| `DATABASE_URL` | `postgres://league:league@localhost:5433/league?sslmode=disable` | PostgreSQL DSN |

Copy [`.env.example`](.env.example) to `.env` for local development.

## Project layout

```
cmd/api/                       Composition root (config, DB, wiring, server)
internal/domain/               Domain models and standings logic
internal/repository/           Repository interfaces
internal/repository/postgres/  PostgreSQL implementations
internal/service/              Application services
internal/simulation/           Match simulator
internal/http/                 Router, middleware, health
internal/http/v1/              v1 route registration
internal/http/handler/         HTTP handlers
migrations/                    SQL migrations
web/static/                    Static frontend (HTML/CSS/JS)
docs/                          Architecture, SQL notes, UI roadmap, prompt history
```

## Development

```bash
make fmt      # gofmt + goimports
make test     # unit tests
make tidy     # go mod tidy
make build    # build binary to bin/league-api
```

## AI-assisted development

Prompt history for Cursor-assisted work is in [`docs/prompt-log.md`](docs/prompt-log.md).

Import [`docs/postman_collection.json`](docs/postman_collection.json) into Postman for ready-made requests (`{{base_url}}` defaults to `http://localhost:8080`).

## License

Case submission for Insider One.
