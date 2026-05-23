# Insider One Backend Case — Football League Simulation

Go backend and static browser UI for a 4-team, 4-week football league simulation. The API persists fixtures and results in PostgreSQL, computes standings, and runs Monte Carlo championship predictions after week 4. A vanilla HTML/CSS/JS frontend at **http://localhost:8080** drives the demo without a separate frontend build step.

## Requirements

- Go 1.26+
- Docker & Docker Compose
- `psql` (for migrations)
- `curl` or [Postman](https://www.postman.com/) for API exploration

## Setup

```bash
# 1. Start PostgreSQL (host port 5433)
docker compose up -d

# 2. Set database connection (required for migrate and run)
export DATABASE_URL="postgres://league:league@localhost:5433/league?sslmode=disable"

# 3. Apply migrations
make migrate

# 4. Build and run the API + static UI
make run
```

Optional: copy environment defaults for your shell or IDE:

```bash
cp .env.example .env
set -a && source .env && set +a
```

The application reads configuration from the process environment (`HTTP_ADDR`, `DATABASE_URL`). It does **not** load `.env` automatically — export variables into your shell or configure your IDE.

Verify the server:

```bash
curl http://localhost:8080/health
```

## Web UI

Open **http://localhost:8080** after `make run`. The page loads league state from `GET /api/v1/league/state` and renders three panels:

| Panel | Content |
|-------|---------|
| **League Table** | Standings (PTS, P, W, D, L, GD) in backend rank order |
| **Match Results** | Current week fixtures — scores when played, `vs` when scheduled |
| **Championship Predictions** | Title probabilities or season-end champion |

### Buttons

- **Next Week** (under Match Results) — calls `POST /api/v1/league/play-next-week`, simulates the next unplayed week, then refreshes the page state. Disabled while a request is in flight or when the season is complete.
- **Play All** (under League Table) — calls `POST /api/v1/league/play-all`, simulates every remaining week in order, then refreshes. Disabled while a request is in flight or when the season is complete.
- **Reset League** (under Championship Predictions) — calls `POST /api/v1/league/reset`, clears all results, returns to week 1 with zeroed standings, and reloads state from `GET /api/v1/league/state`. All three action buttons are disabled while any request is in flight; **Reset League** stays enabled when the season is complete so you can start over.

After a successful reset, the UI shows week 1, unplayed fixtures (`vs`), zeroed league table rows, and the predictions unavailable message (*Predictions will be available after week 4.*). **Play All** and **Next Week** are re-enabled.

### Predictions

- **Before week 4:** the predictions panel shows *Predictions will be available after week 4.*
- **After week 4 is complete** (all four weeks played, season still open or finished): Monte Carlo title percentages per team.
- **Season finished:** the final champion is shown prominently.

Static assets live in `web/static/` (`index.html`, `styles.css`, `app.js`). See [docs/ui-roadmap.md](docs/ui-roadmap.md) for UI design notes and acceptance criteria.

## API endpoints (v1)

Base URL: `http://localhost:8080`

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Liveness check |
| POST | `/api/v1/league/reset` | Clear results, reset to week 1, preserve or regenerate 6-week fixtures |
| GET | `/api/v1/league/state` | Frontend aggregate: standings, week matches, predictions, champion |
| GET | `/api/v1/league/table` | League standings |
| POST | `/api/v1/league/play-next-week` | Simulate the next unplayed week |
| POST | `/api/v1/league/play-all` | Simulate all remaining weeks |
| GET | `/api/v1/matches` | List all matches |
| GET | `/api/v1/weeks` | List week numbers with fixtures |
| GET | `/api/v1/weeks/{week}/matches` | Matches for a week |
| PUT | `/api/v1/matches/{id}` | Edit a match result (recalculates standings) |
| GET | `/api/v1/predictions` | Championship probabilities (after week 4 complete) |

## Sample `curl` commands

```bash
export BASE_URL="http://localhost:8080"
export DATABASE_URL="postgres://league:league@localhost:5433/league?sslmode=disable"

# Health
curl "$BASE_URL/health"

# Reset league (clears scores, week 1, standings at zero)
curl -X POST "$BASE_URL/api/v1/league/reset"

# League state (UI aggregate)
curl "$BASE_URL/api/v1/league/state"

# League table
curl "$BASE_URL/api/v1/league/table"

# Play next week
curl -X POST "$BASE_URL/api/v1/league/play-next-week"

# Play all remaining weeks
curl -X POST "$BASE_URL/api/v1/league/play-all"

# Matches
curl "$BASE_URL/api/v1/matches"

# Predictions (available after all four weeks are completed)
curl "$BASE_URL/api/v1/predictions"
```

Typical API flow: `POST /league/reset` → `play-next-week` (repeat) or `play-all` → `GET /league/table` → after six weeks complete, `GET /predictions`.

### Reset behavior

`POST /api/v1/league/reset`:

- Clears all match results (`status = scheduled`, goals `NULL`)
- Resets `league_state` to week 1 with zero completed weeks
- Keeps all teams unchanged
- Preserves the existing 12-match schedule when present; otherwise generates a new valid 6-week schedule (`SIMULATION_SEED`)
- After reset, `GET /api/v1/league/table` shows every team with zero played/won/drawn/lost/goals/points
- Predictions remain unavailable until enough weeks are completed (before week 4 immediately after reset)

Import [`docs/postman_collection.json`](docs/postman_collection.json) for a full Postman collection (`{{base_url}}` defaults to `http://localhost:8080`).

## Architecture

Layered design with constructor-based dependency injection from `cmd/api/main.go`:

| Layer | Package | Responsibility |
|-------|---------|----------------|
| **Domain** | `internal/domain` | Models, standings calculation, pure business rules |
| **Repository** | `internal/repository`, `internal/repository/postgres` | Persistence interfaces and PostgreSQL implementations |
| **Service** | `internal/service` | League, match, prediction, and UI aggregate orchestration |
| **Simulation** | `internal/simulation` | Strength-based, seeded match outcome generator |
| **HTTP** | `internal/http`, `internal/http/v1`, `internal/http/handler` | Router, routes, thin handlers (no business logic) |

Request flow: **HTTP handler → service → repository → PostgreSQL**. Standings and predictions are computed in domain/service layers from stored match data; handlers do not embed business rules.

```
POST /api/v1/league/play-next-week
  → LeagueService.PlayNextWeek
  → Simulator (per fixture) → MatchRepository.UpdateResult
  → LeagueRepository.UpdateState

GET /api/v1/league/state
  → LeagueUIComposer.AggregateState
  → LeagueService + MatchService + PredictionService
```

See [docs/architecture.md](docs/architecture.md) for a deeper layer-by-layer description.

## Database schema and migrations

SQL migrations live in `migrations/` and are applied with `make migrate` (requires `DATABASE_URL`).

| Migration | Purpose |
|-----------|---------|
| `000001_init.up.sql` | `teams`, `matches`, `league_state` tables and seed teams |
| `000002_seed_fixtures.up.sql` | Round-robin fixtures for 4 weeks |

Core tables:

- **`teams`** — name, attack/defense ratings
- **`matches`** — week, home/away teams, goals, `scheduled` / `played` status
- **`league_state`** — single row tracking `current_week`, `completed_weeks`, `is_complete`

Useful ad-hoc queries and schema notes: [docs/sql.md](docs/sql.md).

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `HTTP_ADDR` | `:8080` | API listen address |
| `DATABASE_URL` | `postgres://league:league@localhost:5433/league?sslmode=disable` | PostgreSQL DSN (port **5433** matches `docker-compose.yml`) |

Copy [`.env.example`](.env.example) to `.env` for local development.

## Project layout

```
cmd/api/                       Composition root (config, DB, wiring, server)
internal/domain/               Domain models and standings logic
internal/repository/           Repository interfaces
internal/repository/postgres/  PostgreSQL implementations
internal/service/              Application services
internal/simulation/           Match simulator
internal/http/                 Router, middleware, health, static file serving
internal/http/v1/              v1 route registration
internal/http/handler/         HTTP handlers
migrations/                    SQL migrations
web/static/                    Static frontend (HTML/CSS/JS)
docs/                          Architecture, SQL, UI roadmap, prompt history, Postman
```

## Development

```bash
export DATABASE_URL="postgres://league:league@localhost:5433/league?sslmode=disable"

make fmt      # gofmt + goimports
make test     # unit tests
make tidy     # go mod tidy
make build    # build binary to bin/league-api
```

## Documentation

| Document | Description |
|----------|-------------|
| [docs/architecture.md](docs/architecture.md) | Layer design and data flows |
| [docs/sql.md](docs/sql.md) | Schema overview and sample queries |
| [docs/ui-roadmap.md](docs/ui-roadmap.md) | Static UI goals, panels, and acceptance criteria |
| [docs/prompt-log.md](docs/prompt-log.md) | Cursor prompt history for this case |
| [docs/postman_collection.json](docs/postman_collection.json) | Postman collection for all v1 endpoints |

## AI-assisted development

Prompt history for Cursor-assisted work is recorded in [`docs/prompt-log.md`](docs/prompt-log.md).

## License

Case submission for Insider One.
