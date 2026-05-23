# Insider One Backend Case — Football League Simulation

Go backend for a 4-team football league simulation with REST API, PostgreSQL persistence, and championship predictions after week 4.

## Status

Initial project skeleton: domain models, repository/service interfaces, HTTP router, and database migration draft. Business logic and PostgreSQL repositories are not implemented yet.

## Requirements

- Go 1.26+
- Docker & Docker Compose (PostgreSQL)
- [Postman](https://www.postman.com/) or similar for API exploration

## Quick start

```bash
# Start PostgreSQL
make docker-up

# Apply schema (draft)
export DATABASE_URL="postgres://league:league@localhost:5433/league?sslmode=disable"
psql "$DATABASE_URL" -f migrations/000001_init.up.sql

# Build and run API
make run
```

Health check: `GET http://localhost:8080/health`

## API (v1)

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/league/reset` | Reset league and fixtures |
| GET | `/api/v1/league/table` | League standings |
| POST | `/api/v1/league/play-next-week` | Simulate next week |
| POST | `/api/v1/league/play-all` | Simulate remaining weeks |
| GET | `/api/v1/matches` | All matches |
| GET | `/api/v1/weeks` | Week numbers |
| GET | `/api/v1/weeks/{week}/matches` | Matches for a week |
| PUT | `/api/v1/matches/{id}` | Edit match result |
| GET | `/api/v1/predictions` | Championship probabilities (after week 4) |

## Project layout

```
cmd/api/              Application entrypoint
internal/domain/      Domain models
internal/repository/  Repository interfaces
internal/service/     Service interfaces
internal/simulation/  Match simulation interface
internal/http/        Chi router and thin handlers
migrations/           SQL schema
docs/                 Additional documentation (Postman, deployment)
```

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `HTTP_ADDR` | `:8080` | API listen address |
| `DATABASE_URL` | `postgres://league:league@localhost:5433/league?sslmode=disable` | PostgreSQL DSN |

## AI-assisted development

Prompt history for Cursor-assisted work on this case is maintained in [`docs/prompt-log.md`](docs/prompt-log.md). Each entry records the prompt, a short summary of the assistant output, files touched, and manual follow-up notes.

## Development

```bash
make fmt      # gofmt + goimports
make test     # unit tests (to be added)
make tidy     # go mod tidy
```

## Deployment

<!-- TODO: document production deployment (Docker image, env vars, migrations) -->

## License

Case submission for Insider One.
