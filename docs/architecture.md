# Architecture

## Overview

The application simulates a 4-team, 4-week football league (12 fixtures). The API exposes league control, standings, match results, manual edits, and championship predictions after week 4.

## Layers

### Domain (`internal/domain`)

Pure Go types and rules with no I/O:

- `Team`, `TeamStrength`, `Match`, `Standing`, `LeagueState`, `ChampionshipPrediction`
- `CalculateStandings` — Premier League-style points (3/1/0) and ranking by points, goal difference, goals for, then team name
- League constants: 4 teams, 4 weeks, 3 matches per week

### Repository (`internal/repository`)

Interfaces define persistence contracts:

- `TeamRepository` — list/get teams
- `MatchRepository` — list/get/update matches, reset results
- `LeagueRepository` — league state, fixture seeding, reset

PostgreSQL implementations in `internal/repository/postgres` use `database/sql` and the pgx driver.

### Service (`internal/service`)

Orchestrates use cases; depends on repositories and the simulator interface:

- **LeagueService** — reset, table, play next week / all, state sync
- **MatchService** — list matches, edit results, refresh league state after edits
- **PredictionService** — Monte Carlo title probabilities (10,000 iterations by default) after week 4

### Simulation (`internal/simulation`)

`StrengthSimulator` generates goals from attack/defense ratings with home advantage and a per-match seed for deterministic runs.

### HTTP (`internal/http`)

- `router.go` — Chi middleware, `/health`, mounts `/api/v1`
- `v1/routes.go` — route registration only
- `handler/` — parse request, call service, write JSON; no business rules

## Composition root

`cmd/api/main.go`:

1. Load config from environment
2. Open and ping PostgreSQL (`DATABASE_URL`, port **5433** locally)
3. Construct repositories, simulator, services
4. Build router and start HTTP server with graceful shutdown

## Data flow examples

**Play next week:** `POST /api/v1/league/play-next-week` → `LeagueService.PlayNextWeek` → load unplayed week fixtures → `Simulator` per match → `MatchRepository.UpdateResult` → update `league_state`.

**Standings:** `GET /api/v1/league/table` → load teams and matches → `domain.CalculateStandings`.

**Predictions:** `GET /api/v1/predictions` → verify week 4 complete → Monte Carlo over remaining fixtures → percentage per team.
