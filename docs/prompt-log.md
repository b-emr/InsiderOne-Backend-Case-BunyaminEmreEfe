# AI-Assisted Development — Prompt Log

This file records important prompts used with Cursor (or other AI assistants) during development of the Insider One Backend Case. Update it after each significant AI-assisted session.

---

## Entry template

Copy the block below for each new entry:

```markdown
### [Prompt title]

**Date/time:** YYYY-MM-DD HH:MM (timezone)

**Full prompt:**
> (paste full prompt text)

**Cursor output summary:**
- (bullet summary of what the assistant did)

**Files changed:**
- `path/to/file`

**Manual follow-up notes:**
- (decisions, review items, deferred work)
```

---

## Entries

### Initial Go backend project structure

**Date/time:** 2026-05-23 (session start — exact time TBD)

**Full prompt:**
> Read AGENTS.md and .cursor/rules/backend-case.mdc.
>
> Create the initial Go backend project structure for this case.
>
> Do not implement the full project yet.
>
> Create:
> - package layout
> - basic domain models
> - repository interfaces only
> - service interfaces only
> - basic HTTP router skeleton using Chi
> - Docker Compose skeleton for PostgreSQL
> - migrations folder with initial SQL schema draft
> - Makefile
> - README skeleton
>
> Keep the architecture clean.
> Do not put business logic into HTTP handlers.
> Use interface-based design and struct composition.

**Cursor output summary:**
- Read `AGENTS.md` and `.cursor/rules/backend-case.mdc` for case requirements.
- Created package layout under `cmd/api`, `internal/domain`, `internal/repository`, `internal/service`, `internal/simulation`, `internal/http`, `internal/config`.
- Added domain models: `Team`, `Match`, `Standing`, `LeagueState`, `ChampionshipPrediction`, and league constants (4 teams, 4 weeks).
- Defined repository interfaces: `TeamRepository`, `MatchRepository`, `LeagueRepository`.
- Defined service interfaces: `LeagueService`, `MatchService`, `PredictionService`, and `simulation.Simulator`.
- Implemented thin Chi HTTP handlers and router with all required v1 endpoints; handlers delegate to services only.
- Added `docker-compose.yml` for PostgreSQL 16, migration draft `migrations/000001_init.{up,down}.sql`, `Makefile`, and `README.md` skeleton.
- Wired `cmd/api/main.go` with graceful shutdown; services left `nil` until later implementation (endpoints return 503 when unconfigured).
- Ran `go get github.com/go-chi/chi/v5`, `go mod tidy`, and verified `go build` / `go test ./...`.

**Files changed:**
- `cmd/api/main.go`
- `internal/config/config.go`
- `internal/domain/team.go`
- `internal/domain/match.go`
- `internal/domain/standing.go`
- `internal/domain/league.go`
- `internal/domain/prediction.go`
- `internal/repository/team.go`
- `internal/repository/match.go`
- `internal/repository/league.go`
- `internal/service/league.go`
- `internal/service/match.go`
- `internal/service/prediction.go`
- `internal/simulation/simulator.go`
- `internal/http/router.go`
- `internal/http/response/response.go`
- `internal/http/handler/handler.go`
- `internal/http/handler/league.go`
- `internal/http/handler/match.go`
- `internal/http/handler/prediction.go`
- `migrations/000001_init.up.sql`
- `migrations/000001_init.down.sql`
- `docker-compose.yml`
- `Makefile`
- `README.md`
- `docs/.gitkeep`
- `go.mod`
- `go.sum`

**Manual follow-up notes:**
- Implement PostgreSQL repositories and service layer next.
- Add table-driven tests for standings, ranking, result editing, and prediction.
- Add Postman collection under `docs/` when API stabilizes.
- Confirm Docker host port (5432 vs 5433) matches local `DATABASE_URL` in README.

---

### Create prompt development log

**Date/time:** 2026-05-23 (session — exact time TBD)

**Full prompt:**
> Create docs/prompt-log.md to track all important prompts used during development.
>
> The file should include:
> - Date/time placeholder
> - Prompt title
> - Full prompt text
> - Cursor output summary
> - Files changed
> - Manual follow-up notes
>
> Also add a short section to README.md explaining that docs/prompt-log.md contains the AI-assisted development prompt history.
>
> Do not change application code.

**Cursor output summary:**
- Created `docs/prompt-log.md` with a reusable entry template and logged prior session prompts.
- Added a short “AI-assisted development” section to `README.md` pointing to the prompt log.
- No application code changes (per request).

**Files changed:**
- `docs/prompt-log.md` (new)
- `README.md`

**Manual follow-up notes:**
- Append a new entry after each meaningful AI-assisted change.
- Paste the full prompt verbatim; keep summaries factual and brief.

---

### Domain league standing calculation

**Date/time:** 2026-05-23 (session — exact time TBD)

**Full prompt:**
> Implement domain-level league standing calculation.
>
> Requirements:
> - Add pure domain/service logic to calculate standings from teams and played matches.
> - Do not use database or HTTP in this step.
> - Premier League-like rules:
>   - win = 3 points
>   - draw = 1 point
>   - loss = 0 points
>   - ranking by points, goal difference, goals for, then team name
> - Include played, won, drawn, lost, goals_for, goals_against, goal_difference, points.
> - Ignore unplayed matches.
> - Add table-driven unit tests covering:
>   - win/loss
>   - draw
>   - multiple matches
>   - ranking tie-breakers
>   - unplayed matches ignored
> - Keep handlers unchanged.

**Cursor output summary:**
- Added `Match.IsPlayed()` and `CalculateStandings(teams, matches)` in `internal/domain/standings.go`.
- Pure domain logic: accumulates stats from played matches only; initializes all teams; assigns ranks after sort.
- Sort order: points (desc), goal difference (desc), goals for (desc), team name (asc).
- Added table-driven tests in `internal/domain/standings_test.go` for win/loss, draw, multiple matches, tie-breakers (points, GD, GF, name), and unplayed matches ignored.
- HTTP handlers unchanged; no database usage.
- All domain tests pass (`go test ./internal/domain/ -v`).

**Files changed:**
- `internal/domain/standings.go` (new)
- `internal/domain/standings_test.go` (new)

**Manual follow-up notes:**
- Wire `CalculateStandings` into `LeagueService.Table` when service layer is implemented.
- Premier League head-to-head tiebreaker not implemented (case specifies points, GD, GF, name only).
- Result-editing and prediction tests still pending per AGENTS.md.

