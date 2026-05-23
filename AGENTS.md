# Agent Instructions

Build a Go backend project for the Insider One Backend Case.

## Case Summary

The project is a 4-team football league simulation.

Requirements:
- Use GoLang.
- Use interface-based design.
- Use struct composition.
- Frontend is not required.
- API must be understandable through Postman.
- Include SQL schema and useful queries.
- Include setup and deployment documentation.
- After week 4, expose championship prediction percentages.

Extras:
- Play all remaining league weeks automatically.
- List match results by week.
- Edit match results and recalculate standings.

## Architecture Rules

- Keep domain logic independent from HTTP handlers.
- Do not put business logic inside handlers.
- Use services for league simulation and prediction.
- Use repositories behind interfaces.
- Use constructor-based dependency injection.
- Prefer small packages with clear responsibilities.
- Add table-driven unit tests.

## Suggested Stack

- Go
- Chi router
- PostgreSQL
- Docker Compose
- SQL migrations

## Suggested Packages

- cmd/api
- internal/domain
- internal/service
- internal/repository
- internal/http
- internal/simulation
- migrations
- docs

## Required Endpoints

- POST /api/v1/league/reset
- GET /api/v1/league/table
- POST /api/v1/league/play-next-week
- POST /api/v1/league/play-all
- GET /api/v1/matches
- GET /api/v1/weeks
- GET /api/v1/weeks/{week}/matches
- PUT /api/v1/matches/{id}
- GET /api/v1/predictions

## Quality Rules

- Run gofmt and goimports.
- Add unit tests for standings, ranking, result editing, and prediction.
- Keep handlers thin.
- Prefer deterministic simulation with seed support.