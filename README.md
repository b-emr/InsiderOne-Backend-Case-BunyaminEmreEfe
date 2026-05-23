# Insider One Backend Case — Football League Simulation

Go backend for a 4-team football league simulation with REST API, PostgreSQL persistence, and championship predictions after week 4.

## Status

Domain, repositories, services, and API wiring are implemented.

## Requirements

- Go 1.26+
- Docker & Docker Compose (PostgreSQL)
- [Postman](https://www.postman.com/) or similar for API exploration

## Quick start

```bash
# Local environment variables (HTTP_ADDR, DATABASE_URL)
cp .env.example .env
set -a && source .env && set +a

# Start PostgreSQL
make docker-up

# Apply migrations (requires DATABASE_URL from .env)
make migrate

# Build and run API
make run
```

The application does not load `.env` automatically; export variables into your shell (as above) or set them in your IDE run configuration.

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
internal/repository/postgres/  PostgreSQL implementations
internal/service/     Service interfaces
internal/simulation/  Match simulation interface
internal/http/        HTTP router, middleware, health check
internal/http/v1/       v1 route registration
internal/http/handler/  Thin HTTP handlers
migrations/           SQL schema
docs/                 Additional documentation (Postman, deployment)
```

## Configuration

Copy [`.env.example`](.env.example) to `.env` and adjust values for local development. Commit `.env.example` only; `.env` is gitignored.

| Variable | Default | Description |
|----------|---------|-------------|
| `HTTP_ADDR` | `:8080` | API listen address |
| `DATABASE_URL` | `postgres://league:league@localhost:5433/league?sslmode=disable` | PostgreSQL DSN (also used by `make migrate`) |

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
