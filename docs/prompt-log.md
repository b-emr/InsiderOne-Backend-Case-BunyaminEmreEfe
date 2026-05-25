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

---

### PostgreSQL repository layer

**Date/time:** 2026-05-23 (session — exact time TBD)

**Full prompt:**
> Implement PostgreSQL repository layer.
>
> Important notes:
> - Database port changed. New port 5433. Make changes according to this.
> Requirements:
> - Use database/sql with pgx driver.
> - Implement repository interfaces for teams, matches, and league state.
> - Add constructors like NewTeamRepository(db *sql.DB).
> - Methods should accept context.Context.
> - Keep SQL simple and explicit.
> - Do not put business logic in repositories.
> - Add integration-friendly repository methods:
>   - ListTeams
>   - ListMatches
>   - ListMatchesByWeek
>   - GetMatchByID
>   - UpdateMatchResult
>   - ResetLeagueState if currently defined
> - Update migrations if needed.
> - Do not wire services in main.go yet.

**Cursor output summary:**
- Implemented `internal/repository/postgres` with `Open`, `TeamRepository`, `MatchRepository`, and `LeagueRepository` using `database/sql` and pgx stdlib.
- Added explicit SQL for list/get/update/reset; integration-friendly method aliases (`ListTeams`, `ListMatches`, etc.).
- Extended `LeagueRepository` with `ResetLeagueState`; added `repository.ErrNotFound`.
- Added `migrations/000002_seed_fixtures` (12 fixtures); updated `make migrate` and config default DSN to port 5433.
- `main.go` unchanged (no service wiring). `go build` and tests pass.

**Files changed:**
- `internal/repository/errors.go`
- `internal/repository/league.go`
- `internal/repository/postgres/db.go`
- `internal/repository/postgres/team.go`
- `internal/repository/postgres/match.go`
- `internal/repository/postgres/league.go`
- `internal/config/config.go`
- `migrations/000002_seed_fixtures.up.sql`
- `migrations/000002_seed_fixtures.down.sql`
- `Makefile`
- `README.md`
- `go.mod`
- `go.sum`

**Manual follow-up notes:**
- Wire repositories and services in `main.go` in a later step.
- Optional: repository integration tests against Docker Postgres.
- `SimSeed` remains a code default (not an environment variable).

---

### Environment configuration files

**Date/time:** 2026-05-23 (session — exact time TBD)

**Full prompt:**
> Add environment configuration files based only on the environment variables that are currently used by the codebase.
>
> Requirements:
> - Inspect the existing codebase first, especially:
>   - internal/config
>   - cmd/api
>   - docker-compose.yml
>   - Makefile
>   - README.md
>   - any database connection code
> - Identify all environment variables that are actually read by the application or referenced by scripts/docs.
> - Create a `.env` file for local development using those variables only.
> - Create a `.env.example` file that can be safely committed using those variables only.
> - Do not invent new environment variables.
> - Do not add variables that are not currently read or referenced by the code.
> - Keep values consistent with docker-compose.yml.
> - Use the current local PostgreSQL host port: 5433.
> - Update `.gitignore` so `.env` is ignored but `.env.example` is tracked.
> - If the existing config code has defaults, reflect those defaults in `.env.example` comments or values.
> - If the existing config code expects DATABASE_URL, use:
>   DATABASE_URL=postgres://league:league@localhost:5433/league?sslmode=disable
> - If the existing config code expects APP_PORT or PORT, use the value already implied by the code or README.
> - Do not implement LeagueService.
> - Do not change business logic.
> - Do not add new config fields unless the existing code already requires them.
> - Do not refactor unrelated code.
>
> Also:
> - Update README.md with instructions to copy `.env.example` to `.env`.
> - Update docs/prompt-log.md with this prompt and previous pormpt, a short output summary, changed files, and notes.

**Cursor output summary:**
- Audited codebase: only `HTTP_ADDR` and `DATABASE_URL` are read (`internal/config`) or required (`Makefile migrate`); `SimSeed` is not env-backed.
- Created `.env` (local) and `.env.example` (committable) with defaults matching config and docker-compose (Postgres on host port 5433).
- Updated `.gitignore` to ignore `.env` and explicitly track `.env.example`.
- Updated README quick start and configuration section with `cp .env.example .env` and `source .env` guidance.
- No application code or business logic changes.

**Files changed:**
- `.env` (new, gitignored)
- `.env.example` (new)
- `.gitignore`
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Go does not auto-load `.env`; use shell export or IDE env injection.
- Docker Compose `POSTGRES_*` vars are container-only and were not added to app env files.

---

### Implement LeagueService

**Date/time:** 2026-05-23 (session — exact time TBD)

**Full prompt:**
> Implement LeagueService.
>
> Requirements:
> - Use repository interfaces and simulator interface through dependency injection.
> - Implement:
>   - GetTable(ctx)
>   - PlayNextWeek(ctx)
>   - PlayAllRemainingWeeks(ctx)
>   - ResetLeague(ctx) if interface exists
> - PlayNextWeek should find the next unplayed week and simulate all matches in that week.
> - PlayAllRemainingWeeks should play every remaining unplayed week in order.
> - After each operation, standings must be recalculated from played matches.
> - Keep calculation deterministic when seed is configured.
> - Add unit tests with fake repositories and fake simulator.
> - Do not add HTTP business logic.

**Cursor output summary:**
- Implemented `LeagueServiceImpl` in `internal/service/league_service.go` with DI for team/match/league repositories and `simulation.Simulator` plus base seed.
- Mapped to existing interface: `Table`, `PlayNextWeek`, `PlayAll`, `Reset`, `State`.
- `PlayNextWeek` finds earliest week with unplayed fixtures, simulates them in match ID order, persists results, syncs league state.
- `PlayAll` loops `PlayNextWeek` until `ErrNoUnplayedWeeks`.
- `Table` recalculates standings via `domain.CalculateStandings` on each call.
- Deterministic per-match seeds: `baseSeed + matchID`.
- Added `internal/service/errors.go` with `ErrNoUnplayedWeeks`.
- Added table-driven-style unit tests with fake repos and simulator in `league_service_test.go`. HTTP handlers unchanged.

**Files changed:**
- `internal/service/league_service.go` (new)
- `internal/service/league_service_test.go` (new)
- `internal/service/errors.go` (new)

**Manual follow-up notes:**
- Wire `NewLeagueService` and a real `Simulator` implementation in `main.go` next.
- Implement `MatchService` and `PredictionService` separately.
- Consider mapping `ErrNoUnplayedWeeks` to HTTP 409 in handlers when wiring API.

---

### Implement MatchService

**Date/time:** 2026-05-23 (session — exact time TBD)

**Full prompt:**
> Implement MatchService for match listing and result editing.
>
> Requirements:
> - Implement:
>   - ListMatches(ctx)
>   - ListMatchesByWeek(ctx, week)
>   - EditMatchResult(ctx, matchID, homeGoals, awayGoals)
> - Validate:
>   - match ID must be positive
>   - goals must be non-negative
>   - match must exist
> - After editing a match result, standings should be recalculated from all played matches.
> - If there is a prediction cache or league state, invalidate or update it.
> - Add unit tests using fake repositories.
> - Keep HTTP handlers thin.
> - Add this prompt to prompt-log

**Cursor output summary:**
- Implemented `MatchServiceImpl` in `internal/service/match_service.go` with DI for match, team, and league repositories.
- Added `ListMatches`, `ListMatchesByWeek`, `EditMatchResult`, plus interface methods `List`, `ListByWeek`, `UpdateResult`, and `Weeks`.
- Validation: positive match ID, non-negative goals, existence check via `GetByID`.
- After edit, `refreshDerivedState` runs `domain.CalculateStandings` and persists updated league state via `deriveLeagueState` (no prediction cache in codebase).
- Extended `errors.go` with `ErrInvalidMatchID` and `ErrInvalidGoals`.
- Added unit tests with fake repositories in `match_service_test.go`. HTTP handlers unchanged.

**Files changed:**
- `internal/service/match_service.go` (new)
- `internal/service/match_service_test.go` (new)
- `internal/service/errors.go`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Map validation errors to HTTP 400 when wiring handlers.
- Wire `NewMatchService` in `main.go` alongside `LeagueService`.

---

### Team-strength-based match simulator

**Date/time:** 2026-05-23 (session — exact time TBD)

**Full prompt:**
> Implement team-strength-based match simulator.
>
> Requirements:
> - Use Team.Strength or TeamStrength composition if already defined.
> - Stronger teams should have higher expected goals.
> - Add small home advantage.
> - Support deterministic seed for repeatable tests.
> - Keep simulator independent from database and HTTP.
> - Add unit tests:
>   - generated goals are non-negative
>   - same seed gives same result
>   - stronger team has better aggregate results over many simulations
> - Add this prompt to @docs/prompt-log.md

**Cursor output summary:**
- Implemented `StrengthSimulator` in `internal/simulation/strength_simulator.go` using `TeamStrength` attack/defense ratings.
- Expected goals: `GoalScale * attack / defense`, with `HomeAdvantage` (default 1.08) for the home team.
- Poisson sampling via seeded `math/rand` for deterministic, non-negative integer scores.
- Added unit tests for non-negative goals, seed reproducibility, and stronger-team aggregate dominance over 500 runs.
- No database or HTTP dependencies.

**Files changed:**
- `internal/simulation/strength_simulator.go` (new)
- `internal/simulation/strength_simulator_test.go` (new)
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Wire `NewStrengthSimulator()` into `LeagueService` via `main.go`.
- Tune `GoalScale` / `HomeAdvantage` if simulation feels too high- or low-scoring.

---

### PredictionService (Monte Carlo)

**Date/time:** 2026-05-23 (session — exact time TBD)

**Full prompt:**
> Implement PredictionService using Monte Carlo simulation.
>
> Requirements:
> - Predictions are available only after week 4.
> - Use current standings and remaining unplayed fixtures.
> - Run configurable number of simulations, default 10000.
> - Use team strength based simulator.
> - Return championship probability percentages per team.
> - Probabilities must sum approximately to 100.
> - Support deterministic seed for tests.
> - Add unit tests:
>   - returns error before week 4
>   - probabilities sum to 100
>   - stronger/currently leading teams tend to have higher probability
> - Do not persist predictions unless existing architecture already supports it cleanly.
> - Add this prompt to docs/prompt-log

**Cursor output summary:**
- Implemented `PredictionServiceImpl` in `internal/service/prediction_service.go` with DI for team/match/league repos and `simulation.Simulator`; `NewPredictionService(..., iterations, seed)` defaults iterations to 10000.
- Gated on `league.CompletedWeeks >= 4` via `ErrPredictionsNotAvailable`.
- Monte Carlo: each iteration copies matches, simulates remaining fixtures with `StrengthSimulator` and seeds `baseSeed + iteration*1e6 + matchID`, counts first-place by `CalculateStandings` tie-breakers; percentages rounded to sum exactly 100 (remainder on first sorted row).
- No persistence added.
- Tests: before week 4 error, sum ~100, leader vs weak team, deterministic repeat runs.
- Added `ErrPredictionsNotAvailable` in `internal/service/errors.go`.

**Files changed:**
- `internal/service/prediction_service.go` (new)
- `internal/service/prediction_service_test.go` (new)
- `internal/service/errors.go`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Wire `NewPredictionService` in `main.go` with shared simulator and seed from config when exposing `/predictions`.
- Consider exposing iteration count via env only if product asks (not added to avoid new config).

---

### Wire dependencies in main.go

**Date/time:** 2026-05-23 (session — exact time TBD)

**Full prompt:**
> Wire real dependencies in cmd/api/main.go.
>
> Requirements:
> - Read config from environment variables.
> - Open PostgreSQL connection using DATABASE_URL.
> - Ping database on startup.
> - Create repositories.
> - Create simulator.
> - Create services.
> - Inject services into HTTP handlers.
> - Keep graceful shutdown.
> - Ensure /health works.
> - Ensure non-health endpoints no longer return 503 when database is available.
> - Add this prompt to prompt-log

**Cursor output summary:**
- Updated `cmd/api/main.go` to load config, open PostgreSQL via `postgres.Open` (ping on connect), and `defer db.Close()`.
- Wired `TeamRepository`, `MatchRepository`, `LeagueRepository`, shared `StrengthSimulator`, and `LeagueService`, `MatchService`, `PredictionService` into `handler.NewHandlers`.
- Preserved graceful HTTP shutdown; `/health` remains independent of services in the router.
- API endpoints use real services when the database is reachable (no more nil-service 503).

**Files changed:**
- `cmd/api/main.go`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Run with `source .env`, `make docker-up`, `make migrate`, then `make run`.
- Map service validation errors to HTTP 4xx in handlers as a follow-up if desired.

---

### Refactor HTTP application structure

**Date/time:** 2026-05-23 (session — exact time TBD)

**Full prompt:**
> Refactor HTTP application structure without changing business logic.
>
> Target structure:
> - Keep main.go in cmd/api/main.go as the composition root.
> - Move route registration into internal/http and internal/http/v1.
> - main.go should only load config, connect database, create repositories, create services, build router, and start the server.
> - Use /api/v1 as the API prefix.
> - Keep handlers thin.
> - Do not put business logic in main.go or route files.
> - Preserve existing endpoints.
> - Update README endpoint examples if paths change.
> - Update docs/prompt-log.md with this prompt, output summary, changed files, and notes.
> - Add this prompt to prompt-log

**Cursor output summary:**
- Split route registration: `internal/http/router.go` owns middleware, `/health`, and mounts `/api/v1`; `internal/http/v1/routes.go` registers all v1 endpoints via `RegisterRoutes`.
- Extracted `/health` handler to `internal/http/health.go`.
- `cmd/api/main.go` unchanged in responsibility (composition root only); endpoint paths preserved under `/api/v1`.
- Updated README project layout; API path table unchanged.

**Files changed:**
- `internal/http/router.go`
- `internal/http/health.go` (new)
- `internal/http/v1/routes.go` (new)
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Handlers remain in `internal/http/handler`; no business logic added to route files.
- Consider moving handler packages under `internal/http/v1/handler` only if v2 API is introduced later.

---

### Update README and docs

**Date/time:** 2026-05-23 (session — exact time TBD)

**Full prompt:**
> Update README.md and docs.
>
> Requirements:
> - Use port 5433 in all local database examples.
> - Include setup steps:
>   - docker compose up -d
>   - export DATABASE_URL
>   - run migrations
>   - make run
> - Include API endpoint list.
> - Include sample curl commands.
> - Include explanation of architecture:
>   - domain
>   - service
>   - repository
>   - http
>   - simulation
> - Include SQL schema and useful queries.
> - Mention docs/prompt-log.md as prompt history.
> - Add this prompt to prompt-log

**Cursor output summary:**
- Rewrote `README.md` with full setup (port 5433), API table, sample `curl` flow, architecture summary, links to docs, and prompt-log reference.
- Added `docs/architecture.md` with layer responsibilities and request-flow notes.
- Added `docs/sql.md` with schema overview, migration commands, and useful `psql` queries.
- Appended this prompt to `docs/prompt-log.md`.

**Files changed:**
- `README.md`
- `docs/architecture.md` (new)
- `docs/sql.md` (new)
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Add Postman collection under `docs/` if needed for reviewers.
- Deployment section still TODO in README.

---

### Postman collection

**Date/time:** 2026-05-23 (session — exact time TBD)

**Full prompt:**
> Create docs/postman_collection.json for all API endpoints.
>
> Include requests for:
> - health
> - get league table
> - play next week
> - play all
> - list matches
> - list matches by week
> - edit match result
> - get predictions
> Use base URL variable: {{base_url}} with default http://localhost:8080.
> - add this prompt to prompt-log

**Cursor output summary:**
- Created `docs/postman_collection.json` (Postman v2.1) with collection variable `base_url` defaulting to `http://localhost:8080`.
- Added folders: Health, League (reset, table, play-next-week, play-all), Matches (list, weeks, list by week, edit result), Predictions.
- Collection variables `week` and `match_id` for parameterized paths and edit body example JSON.

**Files changed:**
- `docs/postman_collection.json` (new)
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Import via Postman → Import → `docs/postman_collection.json`.
- Also added Reset League and List Weeks for full v1 API parity with the router.

---

### Frontend UI roadmap

**Date/time:** 2026-05-23 (session — exact time TBD)

**Full prompt:**
> Create a frontend implementation roadmap for the league simulation UI.
>
> Requirements:
> - Do not implement the UI yet.
> - Add docs/ui-roadmap.md.
> - The UI should match the provided case screenshot conceptually:
>   - league table
>   - current week match results
>   - championship predictions after week 4
>   - Play All button
>   - Next Week button
> - Recommend a simple static frontend served by the Go backend.
> - Propose web/static/index.html, styles.css, and app.js.
> - Propose GET /api/v1/league/state as an aggregate endpoint for frontend consumption.
> - Explain button behavior:
>   - Play All plays all remaining weeks and refreshes state
>   - Next Week plays the next week and refreshes state
> - Explain prediction behavior:
>   - before week 4, show unavailable message
>   - week 4 and later, show percentages
>   - after league completion, show champion/final state
> - Include implementation phases and acceptance criteria.
> - Update docs/prompt-log.md with this prompt, output summary, changed files, and notes.
> - Do not change application code.

**Cursor output summary:**
- Added `docs/ui-roadmap.md` planning static UI under `web/static/` (index.html, styles.css, app.js) served by Go.
- Documented screen sections, proposed `GET /api/v1/league/state` aggregate JSON, button flows, and prediction panel rules by season phase.
- Defined implementation phases 0–3 with acceptance criteria and manual test checklist.
- No application code changes.

**Files changed:**
- `docs/ui-roadmap.md` (new)
- `docs/prompt-log.md`

**Manual follow-up notes:**
- `LeagueService.State` exists but has no HTTP route yet; Phase 2 should add `/league/state` composer endpoint.
- Link `docs/ui-roadmap.md` from README when UI work starts.

---

### Frontend aggregate state endpoint

**Date/time:** 2026-05-23 (session — exact time TBD)

**Full prompt:**
> Implement the frontend aggregate state endpoint.
>
> Requirements:
> - Add GET /api/v1/league/state.
> - This endpoint should be designed for the static frontend.
> - It should return:
>   - current_week
>   - is_finished
>   - standings
>   - current_week_matches
>   - predictions if available
>   - champion if the league is finished
> - Do not duplicate business logic.
> - Compose existing LeagueService, MatchService, and PredictionService methods.
> - If a new response DTO is needed, define it in the HTTP/v1 layer or a suitable response package.
> - Predictions behavior:
>   - before week 4: return an empty predictions array and a message like "Predictions will be available after week 4"
>   - week 4 or later: return championship prediction percentages
>   - if league is finished: return final champion information
> - Keep handlers thin.
> - Add tests if the project already has handler tests; otherwise add minimal service-level or handler-level coverage where appropriate.
> - Update README.md with the new endpoint.
> - Update docs/ui-roadmap.md if the implementation differs from the planned contract.
> - Update docs/prompt-log.md with this prompt, output summary, changed files, and notes.

**Cursor output summary:**
- Added `LeagueUIComposer` (`LeagueUIService`) composing `State`, `Table`, `ListByWeek`, and `Championship` from existing services.
- Added HTTP DTOs in `internal/http/response/league_state.go` and thin `GET /api/v1/league/state` handler.
- Predictions: unavailable message before week 4; percentages when `completed_weeks >= 4`; `champion` from table leader when `is_finished`.
- Wired composer in `cmd/api/main.go`; added service and response tests; updated README, ui-roadmap, Postman collection.

**Files changed:**
- `internal/service/league_ui_service.go` (new)
- `internal/service/league_ui_service_test.go` (new)
- `internal/http/response/league_state.go` (new)
- `internal/http/response/league_state_test.go` (new)
- `internal/http/handler/league.go`
- `internal/http/handler/handler.go`
- `internal/http/v1/routes.go`
- `cmd/api/main.go`
- `README.md`
- `docs/ui-roadmap.md`
- `docs/postman_collection.json`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Flat JSON contract differs slightly from early roadmap nested `league` object — ui-roadmap updated.
- Phase 1 static UI can now call `/api/v1/league/state` exclusively.

---

### Static frontend serving

**Date/time:** 2026-05-23 (session — exact time TBD)

**Full prompt:**
> Add static frontend serving support.
>
> Requirements:
> - Create web/static/index.html.
> - Create web/static/styles.css.
> - Create web/static/app.js.
> - Serve the UI from GET /.
> - Serve static assets from /static/*.
> - Keep API routes under /api/v1 unchanged.
> - Do not use React, Vue, Vite, or any frontend build tool.
> - Use plain HTML, CSS, and vanilla JavaScript.
> - The initial page should include the main layout:
>   - page title
>   - league table panel
>   - match results panel
>   - predictions panel
>   - Play All button
>   - Next Week button
> - The UI may show placeholder loading text until app.js fetches real data.
> - Update README.md with "Open http://localhost:8080 to use the UI".
> - Update docs/prompt-log.md with this prompt, output summary, changed files, and notes.

**Cursor output summary:**
- Added `web/static/index.html`, `styles.css`, and `app.js` (vanilla JS calling `/api/v1/league/state`, Next Week, Play All).
- Registered static routes in `internal/http/static.go`: `GET /` serves index, `/static/*` serves assets; API unchanged under `/api/v1`.
- UI layout: header, league table, match results, predictions, action buttons; loading placeholders until fetch completes.
- Updated README with UI URL and project layout.

**Files changed:**
- `web/static/index.html` (new)
- `web/static/styles.css` (new)
- `web/static/app.js` (new)
- `internal/http/static.go` (new)
- `internal/http/router.go`
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Run `make run` from repo root so `web/static` resolves relative to cwd.
- Consider `go:embed` if binary is run from another working directory.

---

### League table frontend rendering

**Date/time:** 2026-05-23 (session — exact time TBD)

**Full prompt:**
> Implement league table rendering in the static frontend.
>
> Requirements:
> - In web/static/app.js, fetch GET /api/v1/league/state on page load.
> - Render the standings into the League Table panel.
> - Columns should include:
>   - Team
>   - PTS
>   - P
>   - W
>   - D
>   - L
>   - GD
> - Keep table order exactly as returned by the backend.
> - Add loading and error states.
> - Do not hardcode teams.
> - Do not add any frontend framework.
> - Keep styles simple and close to the case screenshot: table-focused, readable, three-panel layout.
> - Update docs/prompt-log.md with this prompt, output summary, changed files, and notes.

**Cursor output summary:**
- Refactored `renderTable` in `web/static/app.js` to show Team, PTS, P, W, D, L, GD in backend order (no client sort).
- Added `showTableLoading` and `showTableError` for panel-specific loading/error states; `loadState` fetches `/api/v1/league/state` on load.
- Updated `styles.css` to a light, table-focused layout with `.league-table`, leader row highlight, and three-panel readability.
- Added `panel-league` class on the league table section in `index.html`.

**Files changed:**
- `web/static/app.js`
- `web/static/styles.css`
- `web/static/index.html`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Match and prediction panels still use prior rendering; dedicated loading/error per panel can follow same pattern.

---

## Prompt 22 — Current week match results rendering

**User prompt:**
> Implement current week match results rendering in the static frontend.
>
> Requirements:
> - Use the current_week and current_week_matches fields from GET /api/v1/league/state.
> - Render the panel title as "{current_week}th Week Match Result" or a similar readable week title.
> - Render each match as: Home Team  home_goals - away_goals  Away Team
> - If a match is not played yet, show: Home Team  vs  Away Team
> - If there are no matches, show a clear empty state.
> - Keep the UI consistent with the existing table layout.
> - Do not change backend business logic.
> - Update docs/prompt-log.md with this prompt, output summary, changed files, and notes.

**Cursor output summary:**
- Added `renderWeekMatches` in `web/static/app.js` using `current_week`, `current_week_matches`, and `is_finished` from `/api/v1/league/state`.
- Dynamic panel title via `#matches-title` with ordinal week labels (e.g. `1st Week Match Result`); season-complete weeks display week 4 results.
- Played matches render as `Home  score  Away` in a table layout; scheduled matches show `Home  vs  Away`.
- Added `showMatchesLoading` / `showMatchesError` aligned with the league table panel pattern.
- Styled `.match-table` in `styles.css` to mirror `.league-table` spacing and borders.

**Files changed:**
- `web/static/app.js`
- `web/static/index.html`
- `web/static/styles.css`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Predictions panel still uses prior rendering; per-panel loading/error can follow the same pattern if needed.

---

## Prompt 23 — Championship predictions rendering

**User prompt:**
> Implement championship predictions rendering in the static frontend.
>
> Requirements:
> - Use the predictions, current_week, is_finished, champion, and prediction message fields from GET /api/v1/league/state.
> - Behavior:
>   - If current_week is before 4, show "Predictions will be available after week 4."
>   - If current_week is 4 or later and league is not finished, show championship probabilities.
>   - If league is finished, show the final champion prominently.
> - Render each prediction as: Team Name    %Probability
> - Format probabilities cleanly, for example 45% or 45.5%.
> - Do not hardcode team names.
> - Keep the panel visually similar to the case screenshot.
> - Update docs/prompt-log.md with this prompt, output summary, changed files, and notes.

**Cursor output summary:**
- Replaced bar-chart prediction UI with table-based `renderPredictions` driven by `current_week`, `is_finished`, `predictions`, and `champion` from `/api/v1/league/state`.
- Before week 4: shows backend `predictions.message` (fallback: "Predictions will be available after week 4.").
- Week 4+ while season ongoing: renders team/probability rows with `formatProbability` (45% vs 45.5%).
- Season finished: prominent centered champion card from `champion.team_name`.
- Added `showPredictionsLoading` / `showPredictionsError`; styled `.prediction-table` and `.champion-result` to match league table panels.

**Files changed:**
- `web/static/app.js`
- `web/static/index.html`
- `web/static/styles.css`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Backend exposes predictions only after all four weeks are completed (`completed_weeks >= 4`); during week 4 in progress the panel may still show the unavailable message until week 4 finishes.

---

## Prompt 24 — Static frontend UI polish

**User prompt:**
> Polish the static frontend UI to better match the case screenshot.
>
> Requirements:
> - Keep plain HTML, CSS, and vanilla JavaScript.
> - Use a centered page container.
> - Use a three-panel layout on desktop:
>   - League Table
>   - Match Results
>   - Predictions
> - Put Play All button under the League Table area.
> - Put Next Week button under the Match Results area or aligned to the right, similar to the screenshot.
> - Add clear panel titles.
> - Improve table spacing, borders, and readability.
> - Make the layout responsive for smaller screens by stacking panels vertically.
> - Add subtle disabled button styling.
> - Do not change backend logic.
> - Do not add external CSS libraries.
> - Update docs/prompt-log.md with this prompt, output summary, changed files, and notes.

**Cursor output summary:**
- Restructured `index.html` into a centered `.dashboard` CSS grid with three side-by-side panels on desktop.
- Moved **Play All** under the League Table panel (centered) and **Next Week** under Match Results (right-aligned).
- Added `.panel-title` with bottom border; improved table borders via `.table-wrap`, tighter cell padding, uppercase headers, and leader-row highlight consistency.
- Responsive breakpoints at 960px and 480px stack panels vertically and expand buttons to full width on small screens.
- Enhanced disabled button styles for primary/secondary variants without changing `app.js` logic.

**Files changed:**
- `web/static/index.html`
- `web/static/styles.css`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- No backend or `app.js` changes; button IDs unchanged so existing handlers continue to work.

---

## Prompt 25 — README update for completed backend and UI

**User prompt:**
> Update README.md for the completed backend and static UI.
>
> Requirements:
> - Use DATABASE_URL with port 5433 everywhere:
>   postgres://league:league@localhost:5433/league?sslmode=disable
> - Include setup steps:
>   - docker compose up -d
>   - export DATABASE_URL
>   - run migration
>   - make run
> - Include UI usage:
>   - open http://localhost:8080
>   - explain Play All
>   - explain Next Week
>   - explain predictions after week 4
> - Include API endpoint list.
> - Include sample curl commands for:
>   - health
>   - league state
>   - league table
>   - play next week
>   - play all
>   - matches
>   - predictions
> - Include project architecture summary.
> - Include database schema/migration note.
> - Mention docs/prompt-log.md and docs/ui-roadmap.md.
> - Update docs/prompt-log.md with this prompt, output summary, changed files, and notes.
> - Do not change application code.

**Cursor output summary:**
- Rewrote `README.md` for the completed backend + static UI: setup with port **5433** `DATABASE_URL`, UI panel/button/prediction behavior, full v1 endpoint table, requested `curl` samples, architecture summary, migration/schema notes, and links to `docs/prompt-log.md`, `docs/ui-roadmap.md`, and related docs.

**Files changed:**
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- No application code changes; documentation only.

---

## Prompt 26 — Six-week fixture schedule rules

**User prompt:**
> Update the fixture generation and league schedule rules.
>
> New requirements:
> - The league has exactly 4 teams.
> - Each week must contain exactly 2 matches.
> - Each team must play exactly 1 match per week.
> - The league must last exactly 6 weeks.
> - Each pair of teams must play each other exactly 2 times total.
> - The first week should be generated with a random valid pairing.
> - From week 2 onward, teams that played each other in the previous week must not play each other again in the immediately following week.
> - After all teams have played each other twice, the league is finished.
> - For 4 teams, the final fixture list must contain exactly 12 matches total.
>
> Implementation guidance:
> - Prefer a deterministic round-robin style schedule generator with seed support.
> - Preserve deterministic behavior when SIMULATION_SEED is set.
> - Do not allow duplicate same-pair matches more than twice.
> - Do not create 3 matches per week anymore.
> - Update migrations/seed data if fixtures are currently seeded in SQL.
> - If fixtures are generated in Go code, update that logic instead.
> - Make sure reset league regenerates or restores this valid 6-week fixture schedule.
> - Update tests or add new tests for schedule invariants.
> - Do not change UI yet.
> - Update docs/prompt-log.md with this prompt, output summary, changed files, and notes.

**Cursor output summary:**
- Updated domain constants to 6 weeks, 2 matches per week, 12 total matches.
- Added `domain.GenerateSchedule` / `ValidateSchedule` with seeded week-1 pairing and backtracking for weeks 2–6 (no consecutive rematches, each pair exactly twice).
- Moved fixture seeding to Go: `LeagueRepository.ReplaceFixtures` deletes and inserts generated fixtures; `Reset` regenerates schedule using `SIMULATION_SEED` (via `config.Load`).
- Removed SQL fixture inserts from `000002`; updated `000001` constraints and added `000003_six_week_league` migration for existing databases.
- Adjusted prediction availability to `completed_weeks >= 6`; updated service/UI tests.

**Files changed:**
- `internal/domain/league.go`
- `internal/domain/schedule.go` (new)
- `internal/domain/schedule_test.go` (new)
- `internal/repository/league.go`
- `internal/repository/postgres/league.go`
- `internal/service/league_service.go`
- `internal/service/league_service_test.go`
- `internal/service/league_service_schedule_test.go` (new)
- `internal/service/league_ui_service_test.go`
- `internal/service/prediction_service_test.go`
- `internal/service/errors.go`
- `internal/http/response/league_state.go`
- `internal/config/config.go`
- `migrations/000001_init.up.sql`
- `migrations/000002_seed_fixtures.up.sql`
- `migrations/000003_six_week_league.up.sql` (new)
- `migrations/000003_six_week_league.down.sql` (new)
- `Makefile`
- `.env.example`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- After `make migrate`, run `POST /api/v1/league/reset` to generate the 6-week schedule (no SQL seed rows).
- Existing databases with the old 4-week fixture layout should reset the league to replace fixtures.
- Static UI still references week 4 for predictions copy; not changed per request.

---

## Prompt 27 — League reset functionality

**User prompt:**
> Implement league reset functionality.
>
> Requirements:
> - Add or complete endpoint: POST /api/v1/league/reset
> - Reset behavior: clear results, unplayed matches, null goals, initial week, preserve teams, preserve/regenerate 6-week schedule, initial league state
> - League table all zeros after reset
> - Predictions not visible before week 4 after reset
> - Service-level tests; repository tests if project has them
> - Thin handlers; update README and prompt-log

**Cursor output summary:**
- Completed `LeagueService.Reset`: preserves fixtures when 12 matches exist (`ResetAll`), otherwise `ReplaceFixtures`; always `ResetLeagueState` to week 1.
- Added `MatchRepository.Count` and postgres implementation; handler `POST /api/v1/league/reset` already wired.
- Added service tests (`league_service_reset_test.go`) for zeroed standings, initial state, cleared results, preserve vs regenerate paths, predictions unavailable after reset.
- Added handler test `league_reset_test.go`. No new postgres repository test package (none existed).

**Files changed:**
- `internal/service/league_service.go`
- `internal/service/league_service_test.go`
- `internal/service/league_service_reset_test.go` (new)
- `internal/repository/match.go`
- `internal/repository/postgres/match.go`
- `internal/http/handler/league_reset_test.go` (new)
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- First run after migrate still requires one reset to create fixtures when the matches table is empty.

---

## Prompt 28 — Reset League button in static frontend

**User prompt:**
> Add a Reset League button to the static frontend.
>
> Requirements:
> - Add a third button to the UI.
> - Button label should be "Reset League".
> - When clicked, it should call POST /api/v1/league/reset
> - After successful reset, reload league state using GET /api/v1/league/state
> - Reset League behavior in UI: clear played results, week 1, predictions unavailable message, re-enable Play All and Next Week
> - Disable all action buttons while reset request is running
> - Show clear error message if reset fails
> - Do not use frontend frameworks
> - Update README UI section
> - Update docs/prompt-log.md

**Cursor output summary:**
- Added **Reset League** button under the Championship Predictions panel in `index.html`.
- Wired `resetLeague()` in `app.js`: `POST /api/v1/league/reset` then `loadState()`; disables all three buttons during requests; shows success/error via status banner.
- `updateButtons` keeps Reset enabled when season is complete; Play All / Next Week re-enable after reset via fresh state.
- Added `.btn-reset` styles; updated README Web UI buttons section.

**Files changed:**
- `web/static/index.html`
- `web/static/app.js`
- `web/static/styles.css`
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Existing `renderState` / `renderPredictions` handle post-reset UI (week 1, vs fixtures, predictions message) without extra logic.

---

## Prompt 29 — Fix league week progression, fixture schedule, reset, and prediction timing

**User prompt:**
> Fix the league week progression, fixture schedule, reset behavior, and prediction timing.
>
> Correct league rules: 4 teams, 6 weeks, 2 matches per week, 12 total matches, each pair plays twice, season finishes only after week 6.
> Week 0 after reset; first Next Week plays week 1; predictions visible when current_week >= 4 (immediately after week 4 is played).
> Update tests, README, ui-roadmap, prompt-log.

**Cursor output summary:**
- Domain: `InitialWeek = 0`, `TotalWeeks = 6`, `MatchesPerWeek = 2`; added `DeriveLeagueState`, `WeekFullyPlayed`, `PredictionsAvailable` in `league_state.go`.
- Services: `playWeek` requires exactly 2 played matches per week; `current_week` tracks latest completed week (0–6); predictions gate uses `current_week >= 4`, not “all weeks complete”.
- Repository/migrations: reset sets `current_week = 0`; migration `000004_week_zero.up.sql` constrains week range 0–6.
- UI: `TOTAL_WEEKS = 6`; week 0 shows “Ready to start — Week 0 of 6” and “No matches played yet.”; predictions when `current_week >= 4`.
- Tests: `league_service_progression_test.go`, updated reset/UI/prediction tests; fixed legacy `league_service_test.go` fixtures to 2 matches/week.
- Docs: README and `docs/ui-roadmap.md` updated for 6-week / week-0 behavior.

**Files changed:**
- `internal/domain/league.go`, `league_state.go`, `league_state_test.go`
- `internal/service/league_service.go`, `league_ui_service.go`, `prediction_service.go`, `match_service.go`, `errors.go`
- `internal/service/league_service_progression_test.go`, `league_service_reset_test.go`, `league_service_test.go`, `league_ui_service_test.go`, `prediction_service_test.go`
- `internal/repository/postgres/league.go`
- `internal/http/response/league_state.go`
- `migrations/000001_init.up.sql`, `000004_week_zero.up.sql`
- `Makefile`
- `web/static/app.js`
- `README.md`, `docs/ui-roadmap.md`, `docs/prompt-log.md`

**Manual follow-up notes:**
- Run `make migrate` then `POST /api/v1/league/reset` on existing DBs to apply week-0 state and valid 6-week fixtures.
- All unit tests pass: `go test ./...`

---

## Prompt 30 — Team detail endpoint for the UI

**User prompt:**
> Implement team detail endpoint for the UI.
>
> Requirements:
> - GET /api/v1/teams/{id}
> - Response: team table fields, current standing, all team matches
> - Reuse existing services; no duplicate standing logic
> - GetTeamByID / ListMatchesByTeamID if needed; GetTeamDetails service method
> - Validate team ID; 404 for missing team; thin handler
> - Standings rows include team_id for UI clicks
> - Tests, README, prompt-log

**Cursor output summary:**
- Added `TeamService.GetDetails`: loads team via existing `TeamRepository.GetByID`, standing via `LeagueService.Table`, matches filtered from `MatchService.List` (no new repository methods).
- Added thin `TeamHandler.GetByID` with 400/404 handling; route registered in `v1/routes.go`.
- Added `TeamDetailResponse` DTO with `id`, `name`, `attack`, `defense`, `standing`, `matches`.
- Added `json:"team_id"` on `domain.Standing.TeamID` so `/league/state` standings expose `team_id` without breaking existing PascalCase UI fields.
- Service and handler tests for success, missing team, and invalid ID.

**Files changed:**
- `internal/domain/standing.go`
- `internal/service/team.go`, `team_service.go`, `team_service_test.go`, `errors.go`
- `internal/http/handler/team.go`, `team_test.go`, `handler.go`
- `internal/http/response/team_detail.go`, `team_detail_test.go`
- `internal/http/v1/routes.go`
- `cmd/api/main.go`
- `internal/service/league_service_test.go` (test team strengths)
- `README.md`, `docs/prompt-log.md`

**Manual follow-up notes:**
- UI can call `GET /api/v1/teams/{id}` when a standings row is clicked; use `team_id` from `/league/state`.

---

## Prompt 31 — Team detail viewing in static frontend

**User prompt:**
> Add team detail viewing to the static frontend.
>
> Requirements:
> - Clickable league table rows using team_id from league state
> - GET /api/v1/teams/{id} on click
> - Modal/panel with team fields, statistics, matches
> - Dynamic field rendering, loading/error states
> - No frontend frameworks; update README and prompt-log

**Cursor output summary:**
- Added team detail modal markup to `index.html`.
- League table rows are clickable (`data-team-id` from `team_id` / `TeamID`); keyboard accessible (Enter/Space).
- `loadTeamDetail` fetches `GET /api/v1/teams/{id}` with loading and error states in the modal.
- Profile, standing, and match sections render API keys dynamically via shared field helpers.
- Modal closes via backdrop, close button, or Escape; styles match existing panel/table design.
- README Web UI section documents team detail interaction.

**Files changed:**
- `web/static/index.html`
- `web/static/app.js`
- `web/static/styles.css`
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Restart `make run` and click a team in the league table to verify the modal.

---

## Prompt 32 — Team edit: attack_power and defense_power only

**User prompt:**
> Update the team edit feature so only team strength attributes are editable.
>
> Requirements:
> - Migrate attack/defense to attack_power/defense_power (1–100)
> - PUT /api/v1/teams/{id} accepts only attack_power and defense_power
> - Reject unsupported fields with 400; validate ranges
> - Simulator uses both fields; deterministic with seed
> - UI: editable inputs for strength only; save refreshes team + league state
> - Tests and docs

**Cursor output summary:**
- Renamed domain `TeamStrength` fields to `AttackPower` / `DefensePower` with `MinTeamPower`/`MaxTeamPower` (1–100).
- Migration `000005_team_power.up.sql` renames legacy columns and scales values; `000001_init.up.sql` seeds 1–100 ratings for fresh installs.
- Added `TeamRepository.UpdateStrength`, `TeamService.UpdateStrength`, `PUT /api/v1/teams/{id}` with JSON whitelist via `DisallowUnknownFields`.
- Simulator normalizes power to effective rating (`power / 50`) for expected goals; attack increases scoring, defense reduces conceding.
- UI team modal: read-only profile/standing/matches; edit form for `attack_power`/`defense_power` only; Save calls PUT then refreshes detail and league state.
- Tests for service/handler validation, simulator behavior, and unsupported field rejection.

**Files changed:**
- `internal/domain/team.go`
- `internal/repository/team.go`, `internal/repository/postgres/team.go`
- `internal/service/team.go`, `team_service.go`, `team_service_test.go`, `errors.go`
- `internal/service/league_service_test.go`, `prediction_service_test.go`
- `internal/simulation/strength_simulator.go`, `strength_simulator_test.go`
- `internal/http/handler/team.go`, `team_test.go`
- `internal/http/response/team_detail.go`
- `internal/http/v1/routes.go`
- `migrations/000001_init.up.sql`, `000005_team_power.up.sql`
- `Makefile`
- `web/static/app.js`, `styles.css`
- `README.md`, `docs/ui-roadmap.md`, `docs/prompt-log.md`

**Manual follow-up notes:**
- Run `make migrate` on existing databases to apply `000005_team_power.up.sql`.
- For a clean local DB: `docker compose down -v && docker compose up -d && make migrate`.

---

## Prompt 33 — Final regression pass (six-week league UI and backend)

**User prompt:**
> Run a final regression pass for the six-week league UI and backend behavior.
>
> Verify fixture rules, UI behavior, API behavior; update README, ui-roadmap, prompt-log, postman_collection. No new features.

**Cursor output summary:**
- Ran `go test ./...` — all packages pass.
- Added `TestGenerateSchedule_AllSeedsMeetLeagueRules` (seeds 1–100) for fixture invariant regression.
- Live API smoke not run in this session (PostgreSQL container was stopped); unit/service tests cover week progression, predictions at week 4, play-all, reset, and team PUT validation.
- Updated README with league rules table, league state field reference, and regression verification checklist.
- Updated `docs/ui-roadmap.md` with implementation status vs original plan and completed phase checkboxes.
- Rewrote `docs/postman_collection.json` with Teams folder, `PUT /api/v1/teams/{id}`, and corrected 6-week descriptions.

**Files changed:**
- `internal/domain/schedule_test.go`
- `README.md`
- `docs/ui-roadmap.md`
- `docs/postman_collection.json`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- For live API smoke: `docker compose up -d && make migrate && make run`, then follow README regression curl steps.
- UI manual checklist in README and `docs/ui-roadmap.md` testing section.

---

## Prompt 34 — DevOps readiness endpoints

**User prompt:**
> Implement DevOps readiness endpoints for the Go API: GET /ping, /healthz, /version, /metrics. Keep existing API and /health. Thin handlers, Prometheus metrics, config for version metadata, tests, README and prompt-log updates. No Dockerfile/Helm/EC2 yet.

**Cursor output summary:**
- Added `internal/http/ops` package with Ping, Healthz (optional DB ping), Version handlers and Prometheus metrics handler + HTTP request middleware.
- Added `internal/version` for build metadata defaults overridable via `-ldflags` or env (`VERSION`, `COMMIT`, `BUILD_TIME`).
- Extended `internal/config` with `BuildInfo()`; wired ops handlers and DB ping in `cmd/api/main.go`.
- Registered routes in `internal/http/router.go` without changing v1 API or static UI; preserved legacy `GET /health`.
- Makefile injects version/commit/build_time at link time; `.env.example` documents optional env vars.
- Tests in `internal/http/ops/handlers_test.go` cover ping, healthz, version defaults, and Prometheus text format.

**Files changed:**
- `internal/http/ops/handlers.go`, `handlers_test.go`, `metrics.go`
- `internal/version/version.go`
- `internal/config/config.go`
- `internal/http/router.go`
- `cmd/api/main.go`
- `Makefile`, `.env.example`, `README.md`, `go.mod`, `go.sum`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Scrape `/metrics` from Prometheus; point Kubernetes probes at `/healthz` (readiness) and `/ping` or `/healthz` (liveness as needed).
- `make build` embeds git commit and UTC build time when git is available.

---

## Prompt 35 — Production Dockerfile and .dockerignore

**User prompt:**
> Implement a production-ready Dockerfile and .dockerignore for the Go API. Multi-stage build, non-root runtime, static UI and migrations in image, HEALTHCHECK on /healthz, build args for VERSION/COMMIT/BUILD_TIME, Makefile docker-build/docker-run/docker-test-smoke, README and prompt-log updates. No Helm/EC2 yet.

**Cursor output summary:**
- Added multi-stage `Dockerfile`: `golang:1.26.3-alpine` builder with `-ldflags` version metadata; `alpine:3.21` runtime with non-root `app` user, `wget` for HEALTHCHECK.
- Image includes binary, `web/static/`, and `migrations/`; exposes 8080; HEALTHCHECK calls `/healthz`.
- Added `.dockerignore` excluding `.git`, `.env`, build artifacts, local DB data, docs, and screenshots while keeping runtime assets.
- Makefile: `docker-build` (build args), `docker-run` (port 8080, runtime env), `docker-test-smoke` (curl ping/healthz/version/metrics).
- README Docker section with build/run/smoke examples and note that `.env` is not baked into the image.

**Files changed:**
- `Dockerfile`, `.dockerignore`
- `Makefile`, `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Start Postgres and run migrations before `make docker-run`; `/healthz` returns 503 if the database is unreachable.
- `docker-test-smoke` expects the container already listening on localhost:8080.

---

## Prompt 36 — Docker Compose API service

**User prompt:**
> Add the API service to docker-compose and make local containerized execution reproducible. compose-up/down/logs/ps, migrate-up, compose-smoke. Document host vs compose DATABASE_URL. No Helm/EC2.

**Cursor output summary:**
- Extended `docker-compose.yml` with `api` service: builds from Dockerfile, depends on postgres healthcheck, port 8080, internal `DATABASE_URL` to `postgres:5432`.
- Kept postgres on host port `5433:5432` for host `psql` and `make migrate-up`.
- Makefile: `compose-up` (`docker compose up --build -d`), `compose-down`, `compose-logs`, `compose-ps`, `migrate-up` (host DSN default), `compose-smoke` (ops + `/api/v1/league/state`). `docker-up` now starts postgres only for native dev.
- README: Option A (full compose) vs Option B (native Go), host vs internal database URL table.

**Files changed:**
- `docker-compose.yml`, `Makefile`, `.env.example`, `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- After `make compose-up`, run `make migrate-up` once before first use.
- `make compose-smoke` requires the stack running on localhost:8080.

---

## Prompt 37 — Helm chart for Kubernetes

**User prompt:**
> Create a Helm chart under charts/league-api for deploying the Go league API to Kubernetes (minikube on EC2 for Track A). Deployment, Service, Ingress, ConfigMap, Secret, ServiceAccount, probes on /healthz, Makefile helm targets, README and prompt-log updates. No EC2/minikube bootstrap or GitHub Actions yet.

**Cursor output summary:**
- Added `charts/league-api` with Chart.yaml, values.yaml, values-dev.yaml, values-prod.yaml, and templates (Deployment, Service, Ingress, ConfigMap, Secret, ServiceAccount, _helpers.tpl, NOTES.txt).
- Deployment: configurable image, port 8080, liveness/readiness on `/healthz`, resources, non-root securityContext, env from ConfigMap + Secret (`DATABASE_URL` placeholder).
- Service: ClusterIP port 80 → targetPort 8080. Ingress configurable via values (hosts, paths, TLS, annotations).
- Makefile: `helm-lint`, `helm-template-dev/prod`, `helm-install-dev`, `helm-upgrade-dev`, `helm-uninstall`.
- README Helm section with minikube/EC2 Track A notes and DATABASE_URL replacement guidance.

**Files changed:**
- `charts/league-api/**`
- `Makefile`, `README.md`, `docs/prompt-log.md`

**Manual follow-up notes:**
- Load image into minikube before `helm-install-dev`; replace placeholder `DATABASE_URL` with cluster-reachable Postgres URL.
- Run migrations against cluster Postgres separately (not auto on pod start).

---

## Prompt 38 — EC2 bootstrap script for Track A minikube

**User prompt:**
> Create scripts/ec2-bootstrap.sh for Ubuntu 22.04/24.04 EC2: Docker, kubectl, Helm, minikube (docker driver, ingress addon), configurable MINIKUBE_* env vars, verification steps. Makefile ec2-bootstrap-docs, README Track A section, prompt-log. No app deploy, no GitHub Actions, no Terraform.

**Cursor output summary:**
- Added `scripts/ec2-bootstrap.sh`: idempotent apt installs, Docker Engine via apt, kubectl/Helm/minikube binaries with amd64/arm64 detection, minikube start (2 CPU / 2200MB defaults), ingress addon, verification commands.
- Handles docker group not yet active in shell via elevated minikube run + ownership fix.
- Makefile `ec2-bootstrap-docs` prints EC2 instructions without executing the script locally.
- README: instance sizing, security group notes, bootstrap steps, cost cleanup, link to script.

**Files changed:**
- `scripts/ec2-bootstrap.sh`
- `Makefile`, `README.md`, `docs/prompt-log.md`

**Manual follow-up notes:**
- Run bootstrap on EC2 only; log out/in after docker group change.
- App deployment and helm install are separate follow-up steps.

---

## Prompt 39 — Fix ec2-bootstrap.sh minikube start

**User prompt:**
> Fix scripts/ec2-bootstrap.sh: line 162 `start: command not found`. Call `minikube start` not bare `start`. No sudo minikube with docker driver. Clear logout/login message if docker group inactive. MINIKUBE_MEMORY=1800 note, bash -n docs, README and prompt-log updates.

**Cursor output summary:**
- Root cause: `run_minikube` executed `"$@"` without `minikube`, so `run_minikube start ...` ran shell command `start`.
- Replaced with direct `minikube start` / `minikube addons` calls; removed sudo minikube path.
- Added `require_not_root`, `require_docker_for_minikube` with re-run instructions; skip `kubectl get nodes` until cluster is up.
- Documented `bash -n`, `MINIKUBE_MEMORY=1800`, two-phase bootstrap (logout/login then re-run).

**Files changed:**
- `scripts/ec2-bootstrap.sh`, `README.md`, `Makefile`, `docs/prompt-log.md`

**Manual follow-up notes:**
- Run as `ubuntu`, not `sudo ./scripts/ec2-bootstrap.sh`.
- After first run, SSH again and re-run script to start minikube.

---

## Prompt 40 — EC2 minikube bootstrap evidence

**User prompt:**
> Add docs/evidence/ec2-bootstrap.md with actual minikube status, kubectl get nodes, kubectl get pods -A outputs from Ubuntu 24.04 EC2 Track A lab. Note ingress-nginx Running, completed admission jobs expected, MINIKUBE_MEMORY=1800, cleanup reminders. Update prompt-log. No app code changes.

**Cursor output summary:**
- Created `docs/evidence/ec2-bootstrap.md` capturing lab command outputs, environment metadata (Ubuntu 24.04, Track A, MINIKUBE_MEMORY=1800), ingress addon interpretation, and AWS cost cleanup reminders.

**Files changed:**
- `docs/evidence/ec2-bootstrap.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Evidence documents bootstrap success only; app Helm deploy is a separate step.

---

## Prompt 41 — Track A public URL documentation

**User prompt:**
> Document production-like public exposure for Track A: docs/evidence/public-url.md, traffic flow EC2:80 → host Nginx → minikube ingress → Ingress → service → pod, Nginx config with Host league-api.dev.local, port-forward debug-only note, README Nginx section, evidence placeholders for ingress/curl commands, prompt-log update. No app code changes.

**Cursor output summary:**
- Added `docs/evidence/public-url.md`: final URL `http://<EC2_PUBLIC_IP>`, traffic flow diagram, host Nginx `proxy_pass` + `Host` header, evidence command placeholders, port-forward marked debug-only, cleanup reminders.
- README: new section "Track A — Public URL (Nginx reverse proxy)"; Helm verify steps split in-cluster vs debug port-forward; documentation table links.

**Files changed:**
- `docs/evidence/public-url.md`
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Paste real command outputs into evidence placeholders after lab run.
- Replace `<minikube-ip>` and `<EC2_PUBLIC_IP>` in Nginx config and curls.

---

## Prompt 42 — GitHub Actions CI/CD pipeline

**User prompt:**
> Implement GitHub Actions CI/CD for Track A: .github/workflows/ci.yml with Go test, Docker build, Trivy scan, GHCR push on main/tags only. Build args VERSION/COMMIT/BUILD_TIME. dependabot optional. Makefile ci-local/docker-scan-local. README CI/GHCR/Helm deploy docs. No AWS creds, no SSH auto-deploy. No app code changes.

**Cursor output summary:**
- Added `.github/workflows/ci.yml`: triggers on PR, push main, tags v*; jobs test + docker (build-push-action, Trivy CRITICAL/HIGH, GHCR login with GITHUB_TOKEN).
- Image tags: `ghcr.io/<owner>/insider-league-api:<sha>`, `:latest` on main, `:<tag>` on version tags; no push on PR.
- Added `.github/dependabot.yml` for github-actions and gomod weekly updates.
- Makefile: `ci-local`, `docker-scan-local`.
- README CI/CD section: workflow summary, GHCR naming, Trivy behavior, Helm deploy from GHCR on EC2/minikube.

**Files changed:**
- `.github/workflows/ci.yml`, `.github/dependabot.yml`
- `Makefile`, `README.md`, `docs/prompt-log.md`

**Manual follow-up notes:**
- Ensure GHCR package visibility allows pulls from EC2 (public package or imagePullSecret).
- SSH auto-deploy from Actions is a future step.

---

## Prompt 43 — Fix Trivy action version in CI

**User prompt:**
> Fix GitHub Actions CI failure: replace aquasecurity/trivy-action@0.30.0 with @0.36.0. Keep workflow behavior unchanged. Update prompt-log.

**Cursor output summary:**
- Updated `.github/workflows/ci.yml` Trivy step from `aquasecurity/trivy-action@0.30.0` to `@0.36.0` (0.30.0 tag not found on GitHub).

**Files changed:**
- `.github/workflows/ci.yml`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Re-run the failed workflow on GitHub to confirm Trivy resolves and scans successfully.

---

## Prompt 44 — Fix Trivy action tag (v prefix)

**User prompt:**
> Fix CI: aquasecurity/trivy-action@0.36.0 not found. Use valid released tag with v prefix: @v0.33.1. Keep workflow behavior unchanged. Update prompt-log.

**Cursor output summary:**
- Updated `.github/workflows/ci.yml`: `aquasecurity/trivy-action@0.36.0` → `@v0.33.1` (Trivy action tags require `v` prefix).

**Files changed:**
- `.github/workflows/ci.yml`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Re-run GitHub Actions workflow to verify action resolution and Trivy scan.

---

## Prompt 45 — Trivy Docker image instead of GitHub Action

**User prompt:**
> Replace aquasecurity/trivy-action with official aquasec/trivy Docker container scan via docker run. Keep build/push/scan behavior, fail on HIGH/CRITICAL. Update README and prompt-log.

**Cursor output summary:**
- Removed `aquasecurity/trivy-action` from CI; scan step uses `docker run aquasec/trivy:latest image --exit-code 1 --severity HIGH,CRITICAL --ignore-unfixed`.
- Build loads image locally (`load: true`); Trivy scans before GHCR push; separate `docker push` step for main/tags only.
- Dropped unused `security-events: write` permission.
- README CI section updated to describe Trivy container scan.

**Files changed:**
- `.github/workflows/ci.yml`
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Re-run workflow; scan runs against local image before push to GHCR.

---

## Prompt 46 — CI/CD and GHCR deployment evidence

**User prompt:**
> Add docs/evidence/ci-cd-ghcr.md with CI workflow summary, GHCR image ghcr.io/b-emr/insider-league-api:latest, Trivy behavior, public package rationale, Helm deploy command, public URL http://51.20.68.60, kubectl/helm/curl outputs. Update README CI section and prompt-log.

**Cursor output summary:**
- Created `docs/evidence/ci-cd-ghcr.md` with lab outputs (deployment image, rollout, pods, svc, ingress, helm list/history, curl pong on public IP).
- README CI/CD section condensed: PR vs main behavior, GHCR public package note, live demo URL, Helm deploy example.
- Documentation table links to evidence doc.

**Files changed:**
- `docs/evidence/ci-cd-ghcr.md`
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Evidence reflects May 2026 EC2 lab (`51.20.68.60`, Helm revision 4).

---

## Prompt 47 — Auth roadmap (design only)

**User prompt:**
> Create docs/auth-roadmap.md before implementation: 5 seeded users (1 super_admin, 4 team_admin), bcrypt, JWT, login/logout UI panel only, buttons stay visible, backend 401/403 with UI error messages, permission rules documented. No code changes yet.

**Cursor output summary:**
- Added `docs/auth-roadmap.md` covering user model, bcrypt/JWT design, permission matrix, API plan, DB schema sketch, backend/frontend implementation order, and explicit UI rule (no role-based button hiding).

**Files changed:**
- `docs/auth-roadmap.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Implementation to follow in separate PRs per roadmap phases.

---

## Prompt 48 — Users table and seeded demo users

**User prompt:**
> Add migration 000006_users: users table (email, password_hash, role, team_id), constraints, 5 seeded users with bcrypt hash for demo password user1234. Map team_admin to existing teams. Update README credentials, prompt-log. No login or frontend yet.

**Cursor output summary:**
- Added `migrations/000006_users.up.sql` / `.down.sql`: `users` table with role/team CHECK constraints; seeds super_admin + four team_admin rows linked to teams by name.
- Single bcrypt hash (cost 10) for demo password `user1234`; no plaintext in SQL.
- Updated `Makefile` migrate target and README demo user table + migration list.

**Files changed:**
- `migrations/000006_users.up.sql`, `migrations/000006_users.down.sql`
- `Makefile`, `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Run `make migrate-up` on existing databases to apply `000006_users.up.sql`.
- Re-seeding on non-empty `users` table will fail on duplicate email — use fresh DB or down migration first.

---

## Prompt 49 — User domain model and repository

**User prompt:**
> Implement User domain model, role constants, UserRepository (GetByEmail, GetByID), PostgreSQL implementation. Do not expose password_hash in API (UserPublic). No JWT or frontend yet. Update prompt-log.

**Cursor output summary:**
- Added `domain.User` with roles `super_admin` / `team_admin`, `User.Public()` for API-safe fields without password hash.
- Added `repository.UserRepository` and `postgres.UserRepository` with GetByEmail/GetByID mapping `users` table.
- Added `domain/user_test.go` for role validation and Public() behavior. No postgres repository tests (none existed in project).

**Files changed:**
- `internal/domain/user.go`, `user_test.go`
- `internal/repository/user.go`
- `internal/repository/postgres/user.go`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Wire `NewUserRepository` in `cmd/api` when auth service is implemented.

---

## Prompt 50 — AuthService with bcrypt and JWT

**User prompt:**
> Implement AuthService: bcrypt verify, jwt/v5 tokens, JWT_SECRET and JWT_EXPIRES_IN_MINUTES config, LoginResult without password hash, tests for login/claims/errors. Update .env.example, README, Helm secret. No UI yet.

**Cursor output summary:**
- Added `AuthService` / `AuthServiceImpl`: Login with GetByEmail + bcrypt, HS256 JWT claims (sub, email, role, team_id, exp, iat), `ParseToken` for tests/middleware later.
- Added `LoginResult` with `domain.UserPublic`; `ErrInvalidCredentials` for unknown email and bad password.
- Extended `config.Load` with `JWT_SECRET` (required for `APP_ENV=production`, documented local default otherwise) and `JWT_EXPIRES_IN_MINUTES`.
- Helm: `JWT_SECRET` in Secret, `JWT_EXPIRES_IN_MINUTES` in ConfigMap.
- Tests: valid login, invalid password, unknown email, claim verification.

**Files changed:**
- `internal/service/auth.go`, `auth_service.go`, `auth_service_test.go`
- `internal/config/config.go`
- `.env.example`, `README.md`
- `charts/league-api/values.yaml`, `templates/configmap.yaml`, `templates/secret.yaml`
- `go.mod`, `go.sum`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Wire `NewAuthService` and login handler in a follow-up step; UI login not implemented yet.

---

## Prompt 51 — Authentication HTTP endpoints

**User prompt:**
> Add POST /api/v1/auth/login and GET /api/v1/auth/me. Thin handlers, DI wiring, 401 on invalid login, Bearer on /me, handler tests, README curl examples. No frontend yet.

**Cursor output summary:**
- Added `AuthHandler` (Login, Me), `response.LoginResponse` / `LoginUser` DTOs without password hash.
- Registered `/api/v1/auth` routes; wired `UserRepository` + `AuthService` in `cmd/api/main.go`.
- Extended `AuthService` interface with `ParseToken`.
- Handler tests: login success/401/400, me success/401, integration login→me.

**Files changed:**
- `internal/http/handler/auth.go`, `auth_test.go`, `handler.go`
- `internal/http/response/auth.go`
- `internal/http/v1/routes.go`
- `internal/service/auth.go`
- `cmd/api/main.go`
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Run `make migrate-up` if `users` table is missing before testing login against the DB.

---

## Prompt 52 — JWT middleware and authorization rules

**User prompt:**
> Add JWT authentication middleware and authorization rules.
>
> Requirements:
> - Add middleware that reads Authorization: Bearer &lt;token&gt;, validates JWT using JWT_SECRET, adds claims to request context.
> - Missing or invalid token → 401.
> - Authorization: PUT /teams/{id} (super_admin any team, team_admin own team only), POST play-next-week/play-all/reset (super_admin only).
> - Read endpoints public; handlers thin; enforce team update in service layer too.
> - Tests: 401 unauthenticated team update, team_admin own/other team, team_admin cannot play next week, super_admin can, 401 unauthenticated reset.
> - Update README.md and docs/prompt-log.md.

**Cursor output summary:**
- Added `internal/authcontext` for authenticated `domain.User` on request context.
- Added `internal/http/bearer` (shared Bearer header parsing) and `internal/http/middleware` (`Authenticate`, `RequireSuperAdmin`).
- Wired protected routes in `internal/http/v1/routes.go`; league mutations require `super_admin`; `PUT /teams/{id}` requires JWT.
- Added `internal/service/authz.go` with `AuthorizeTeamUpdate` / `AuthorizeSuperAdmin`; `TeamServiceImpl.UpdateStrength` checks actor from context.
- Handler maps `ErrUnauthenticated` → 401, `ErrForbidden` → 403.
- Integration tests in `internal/http/v1/authz_test.go`; service tests in `internal/service/authz_test.go`.
- README: auth column on endpoint table, authorization section, curl examples with `Authorization: Bearer`.

**Files changed:**
- `internal/authcontext/context.go`
- `internal/http/bearer/bearer.go`, `errors.go`
- `internal/http/middleware/auth.go`
- `internal/service/authz.go`, `authz_test.go`
- `internal/service/team_service.go`, `team_service_test.go`
- `internal/http/handler/auth.go`, `team.go`, `team_test.go`
- `internal/http/v1/routes.go`, `authz_test.go`
- `internal/http/router.go`
- `cmd/api/main.go`
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Static UI login panel and sending Bearer on protected calls are still follow-up work ([docs/auth-roadmap.md](auth-roadmap.md)).
- `PUT /api/v1/matches/{id}` remains public by design (case requirement did not list it as protected).

---

## Prompt 53 — Static UI login panel

**User prompt:**
> Add a login panel to the static frontend without hiding existing action buttons.
>
> Requirements: email/password login, POST login + localStorage token, GET /me on load, logout, Bearer on protected calls, 401/403 user messages, no framework, update README UI auth section and prompt-log.

**Cursor output summary:**
- Added login panel below the header in `index.html` (email, password, Login; logged-in user info + Logout).
- Extended `app.js`: `localStorage` keys `league_access_token` / `league_user`, `restoreSession()` via `GET /api/v1/auth/me`, login/logout handlers.
- `fetchJSON` adds `Authorization: Bearer` when `auth: true`; maps **401** / **403** to fixed UI messages.
- Protected calls: play-next-week, play-all, reset, team PUT Save. All league action buttons remain visible.
- Styled auth panel in `styles.css` (compact form, user info row).
- README: new **Login and session** subsection under Web UI; manual checklist updated.

**Files changed:**
- `web/static/index.html`
- `web/static/app.js`
- `web/static/styles.css`
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Password is not persisted in `localStorage` (token + user profile only).
- Login errors (bad password) still show the API error text from `POST /auth/login`.

---

## Prompt 54 — JWT deployment configuration

**User prompt:**
> Update deployment configuration for JWT authentication: .env.example, docker-compose, Helm values/Secret, placeholder secrets only, README local and Helm examples, prompt-log. No auth business logic changes unless required for wiring.

**Cursor output summary:**
- `.env.example`: clarified JWT placeholder comments and compose override note.
- `docker-compose.yml`: `APP_ENV`, `JWT_SECRET`, `JWT_EXPIRES_IN_MINUTES` with dev placeholders via `${VAR:-default}`.
- Helm: `jwtExpiresInMinutes` / `jwtSecret` in `values-dev.yaml` and `values-prod.yaml` (prod placeholder `CHANGE_ME_USE_STRONG_JWT_SECRET`); `required` guards in Secret/ConfigMap templates; Secret annotation hint.
- `Makefile` `docker-run`: passes JWT env defaults.
- README: **JWT deployment** table and examples for local, compose, Helm dev/prod/GHCR; updated chart layout and outdated login note.

**Files changed:**
- `.env.example`
- `docker-compose.yml`
- `charts/league-api/values.yaml`, `values-dev.yaml`, `values-prod.yaml`
- `charts/league-api/templates/secret.yaml`, `configmap.yaml`
- `Makefile`
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Production Helm installs must override `secret.jwtSecret`; chart default `CHANGE_ME_USE_STRONG_JWT_SECRET` is intentional placeholder only.
- Compose does not mount `.env` automatically — export vars or rely on inline defaults in `docker-compose.yml`.

---

## Prompt 55 — Fix frontend logout UI state

**User prompt:**
> After Logout, UI still shows "Signed in as …" and Logout button. Clear token, in-memory user, cached user, re-render login panel immediately. Defensive check on load if no token. No backend changes.

**Cursor output summary:**
- Refactored auth UI: `clearAuthState()`, `updateAuthUI()` (replaces `renderAuthPanel`), `isLoggedIn()`, `ensureLoggedOutIfNoToken()`.
- Logout clears localStorage token/user, `currentUser`, and `authUserInfo` DOM; toggles `hidden` on logged-in/out panels.
- `buildFetchHeaders` only sends Bearer when `isLoggedIn()` (no stale token after logout).
- CSS: `[hidden]` on auth panels uses `display: none !important` so `display: flex` does not keep logged-in panel visible.

**Files changed:**
- `web/static/app.js`
- `web/static/styles.css`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Hard-refresh static assets if the browser caches old `app.js`.

---

## Prompt 56 — Environment variables: .env, Compose, and config warnings

**User prompt:**
> Inspect env loading for Compose vs Go. Add env_file: .env for api, override DATABASE_URL for postgres service, config warnings for optional vars and errors for required (no JWT default in production). Update README, .env.example, prompt-log. Validate docker compose config/up/curl.

**Cursor output summary:**
- **Before:** Compose did not inject `.env` into containers (only `${VAR}` substitution from project `.env` if used). Go did not read `.env` files. `api` used inline `environment` with host-substitution defaults.
- **After:** `api` uses `env_file: .env` (`required: false`) + `environment.DATABASE_URL` override for `postgres:5432`. `internal/config` logs warnings for missing optional vars; `DATABASE_URL` and `JWT_SECRET` required when `APP_ENV=production`; local defaults with warnings otherwise. `APP_ENV` default `local`; `APP_PORT` maps to `HTTP_ADDR` when unset.
- Added `internal/config/config_test.go`. Updated README configuration and Compose validation section.

**Files changed:**
- `internal/config/config.go`, `config_test.go`
- `docker-compose.yml`
- `.env.example`
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Host migrations still use shell `DATABASE_URL` (`localhost:5433`), not the container DSN.
- JWT warning logs `(local development placeholder)` instead of the secret value.

---

## Prompt 57 — GitHub Actions EC2 CD deploy

**User prompt:**
> Add CD step: after main CI + GHCR push, SSH to EC2, git pull, helm upgrade with GHCR latest, JWT_SECRET from secrets, rollout restart, curl localhost/ping. Secrets: EC2_HOST, EC2_USER (ubuntu), EC2_SSH_KEY, JWT_SECRET. No secrets in logs. Update README and prompt-log.

**Cursor output summary:**
- Added `.github/workflows/deploy.yml` triggered by `workflow_run` when **CI** completes successfully on **main** (push only, not PRs).
- Remote script: `git pull`, `helm upgrade --install` with `values-dev.yaml`, GHCR image `latest`, `league-postgres` DSN, `secret.jwtSecret` from masked `JWT_SECRET` via `appleboy/ssh-action` `envs`.
- `kubectl rollout restart` + `rollout status`, smoke `curl http://localhost/ping`.
- README: CI vs CD table, GitHub Secrets for deploy, manual EC2 fallback commands.

**Files changed:**
- `.github/workflows/deploy.yml`
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Configure repository secrets before first deploy; `EC2_USER` optional (defaults to `ubuntu` in workflow).
- EC2 must have repo at `~/InsiderOne-Backend-Case-BunyaminEmreEfe`, minikube, helm, kubectl, and Postgres service `league-postgres` reachable from the cluster.
- Tag pushes (`v*`) push images but do not trigger this deploy workflow (main branch only).

---

## Prompt 58 — Revert automatic EC2 deploy; document manual CD

**User prompt:**
> Remove automatic EC2 SSH deploy workflow for security (SSH restricted to maintainer IP). Keep CI (test, build, Trivy, GHCR push). Document manual Helm deploy on EC2 and future CD options (self-hosted runner, GitOps). Update README and prompt-log. Do not change ci.yml or app logic.

**Cursor output summary:**
- Deleted `.github/workflows/deploy.yml` (no GitHub Actions SSH to EC2).
- README: CI publishes to GHCR; deployment to minikube is **manual**; maintainer-only SSH in security group; manual `helm upgrade` commands; future CD notes (self-hosted runner, Argo CD/Flux).
- Removed deploy workflow from project layout table.

**Files changed:**
- `.github/workflows/deploy.yml` (removed)
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- After `main` CI completes, pull latest image on EC2 with the documented Helm commands.
- Prompt 57 auto-deploy workflow is superseded by this decision.

---

## Prompt 59 — LLM feature roadmap (Gemini)

**User prompt:**
> Create docs/llm-roadmap.md for Ask LLM feature: Gemini, integrated Go backend, provider interface, no microservice, auth on POST /api/v1/llm/ask, league context fields, safety rules, README section, prompt-log. No code yet.

**Cursor output summary:**
- Added `docs/llm-roadmap.md`: architecture diagram, monolith rationale, auth (any authenticated user), context payload spec, safety/env table, phased implementation, testing notes.
- README: short **LLM feature (planned)** section and docs table link.
- No application code changes.

**Files changed:**
- `docs/llm-roadmap.md`
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Implement Phase 1 backend before UI; keep `LLM_ENABLED=false` until Gemini key is configured in deployment secrets.

---

## Prompt 60 — LLM config and provider interfaces

**User prompt:**
> Add LLM config (LLM_ENABLED, PROVIDER, MODEL, API_KEY, TIMEOUT, MAX_PROMPT_CHARS), internal/llm Client/Request/Response, DisabledClient, no Gemini HTTP yet, tests, .env/compose/helm, README, prompt-log.

**Cursor output summary:**
- Added `config.LLMConfig` and `loadLLM()` — startup error if enabled without `LLM_API_KEY`; defaults per spec; `LogSummary()` omits API key.
- Added `internal/llm`: `Client`, `Request`, `Response`, `DisabledClient`, `PendingProviderClient`, `NewClient` factory.
- Wired `llm.NewClient` in `cmd/api/main.go` (unused until handler).
- Updated `.env.example`, `docker-compose.yml` (`LLM_ENABLED` default), Helm ConfigMap/Secret/values.
- Config and LLM package tests; README LLM env table.

**Files changed:**
- `internal/config/config.go`, `llm.go`, `config_test.go`
- `internal/llm/` (types, client, errors, disabled, factory, tests)
- `cmd/api/main.go`
- `.env.example`, `docker-compose.yml`
- `charts/league-api/values.yaml`, `templates/configmap.yaml`, `templates/secret.yaml`
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Enabling `LLM_ENABLED=true` starts the API but `Complete` returns `ErrProviderNotImplemented` until Gemini adapter lands.

---

## Prompt 61 — LeagueContextBuilder for LLM

**User prompt:**
> Implement LeagueContextBuilder: structured JSON context (week, standings, teams, matches played/remaining, predictions when week>=4). Reuse services/repos, no handler DB access, no duplicated prediction logic, tests, prompt-log. No Gemini, no UI.

**Cursor output summary:**
- Added `LeagueContext` DTOs (`TeamEntry`, `MatchEntry`, `StandingEntry`, `PredictionEntry`) with JSON tags — no auth/secrets.
- Added `LeagueContextBuilder` + `LeagueContextSource`; `NewLeagueContextBuilderFromServices` wires `LeagueService`, `MatchService`, `PredictionService`, `TeamRepository`.
- Reuses `domain.PredictionsAvailable` and `PredictionService.Championship` (same rules as UI aggregate).
- Splits all matches into played vs scheduled remaining fixtures; current week matches via `ListByWeek`.
- Tests: teams/strength, remaining fixtures, predictions week 4+, no predictions before week 4, JSON sensitive-field scan.

**Files changed:**
- `internal/llm/league_context.go`
- `internal/llm/league_context_builder.go`
- `internal/llm/league_context_test.go`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Wire `NewLeagueContextBuilderFromServices` in `LLMService` when implementing `POST /api/v1/llm/ask`.

---

## Prompt 62 — PromptBuilder for Gemini

**User prompt:**
> Add PromptBuilder: system instructions (analyst rules, week 4 predictions note, no inventing stats), structured league JSON, separate user message, size limits, tests, prompt-log. No Gemini, no UI.

**Cursor output summary:**
- Added `PromptBuilder` / `BuiltPrompt` with `SystemInstruction`, `LeagueContextJSON`, `UserMessage` kept separate.
- System text covers grounded answers, estimate disclaimer, week 4 prediction rule, concise answers, insufficient data.
- `UserPromptBlock()` labels context vs question; user message truncated to `MaxPromptChars` via `NewPromptBuilder`.
- Context JSON compact; trims oldest played/remaining matches if over 48KB budget.
- Tests: context, question, system rules, no sensitive substrings, empty user error.

**Files changed:**
- `internal/llm/prompt_builder.go`
- `internal/llm/prompt_builder_test.go`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Gemini adapter should send `SystemInstruction` as system role and `UserPromptBlock()` as user content.

---

## Prompt 63 — Gemini LLM client

**User prompt:**
> Implement Gemini LLM client: generateContent REST API, config model/key/timeout, PromptBuilder → llm.Response, error handling (missing key, non-2xx, malformed JSON, timeout, empty answer), httptest tests, provider-agnostic Client interface, no new Docker service, README + prompt-log, no UI.

**Cursor output summary:**
- Added `internal/llm/gemini.Client` calling `generativelanguage.googleapis.com/v1beta/models/{LLM_MODEL}:generateContent` with `x-goog-api-key` header (never in URL/logs).
- Maps `BuiltPrompt` → `systemInstruction` + user `contents`; parses `candidates[].content.parts[].text` into `llm.Response`.
- Sentinel errors: `ErrMissingAPIKey`, `ErrProviderHTTP`, `ErrMalformedResponse`, `ErrTimeout`, `ErrEmptyAnswer`.
- `llmprovider.NewClient` wires `gemini` when enabled (avoids import cycle with `internal/llm`).
- `Request` now carries `BuiltPrompt` instead of a raw prompt string.
- Table-driven httptest coverage: success, non-2xx, malformed JSON, timeout, empty answer, missing API key.
- README LLM section updated with Gemini provider notes; `cmd/api` uses `llmprovider.NewClient`.

**Files changed:**
- `internal/llm/types.go`, `errors.go`, `factory.go`, `disabled_test.go`
- `internal/llm/gemini/client.go`, `client_test.go`
- `internal/llmprovider/factory.go`, `factory_test.go`
- `cmd/api/main.go`
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Next: `LLMService` + `POST /api/v1/llm/ask` handler; then static UI Ask LLM panel.

---

## Prompt 64 — Authenticated POST /api/v1/llm/ask

**User prompt:**
> Add authenticated LLM Ask endpoint: POST /api/v1/llm/ask, JWT middleware, any authenticated user, body `{"message":"..."}`, validate message, 503 when disabled, 502/504 provider errors, thin handler, LLMService flow, response with answer/provider/model/current_week/used_predictions, no prompt or secrets in response, tests (401/400/503/success), README + prompt-log, no UI.

**Cursor output summary:**
- Added `LLMService` / `LLMServiceImpl` — validate → `LeagueContextBuilder` → `PromptBuilder` → `llm.Client.Complete` → metadata.
- Added thin `LLMHandler` and route `POST /api/v1/llm/ask` behind `middleware.Authenticate` (no role restriction).
- HTTP mapping: **401** unauthenticated · **400** empty/too-long message · **503** disabled · **502** provider failure · **504** timeout.
- Response DTO: `answer`, `provider`, `model`, `current_week`, `used_predictions` (no internal prompt or API key).
- Moved `NewLeagueContextBuilderFromServices` to `internal/llmwiring` and `ErrPredictionsNotAvailable` to `domain` to avoid import cycles.
- Tests: `internal/http/v1/llm_test.go`, `internal/service/llm_service_test.go`.
- README: endpoint table, auth rules, curl examples.

**Files changed:**
- `internal/service/llm.go`, `llm_service.go`, `llm_service_test.go`, `errors.go`
- `internal/http/handler/llm.go`, `handler.go`
- `internal/http/response/llm.go`
- `internal/http/v1/routes.go`, `llm_test.go`, `authz_test.go`
- `internal/domain/prediction.go`
- `internal/llm/league_context_builder.go`, `league_context_test.go`
- `internal/llmwiring/context_builder.go`
- `internal/service/prediction_service.go`, `league_ui_service.go`, `prediction_service_test.go`
- `cmd/api/main.go`
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Static UI “Ask LLM” panel and Postman collection entry are still pending.

---

## Prompt 65 — Ask LLM static UI panel

**User prompt:**
> Add Ask LLM panel to static frontend: textarea, button, answer/loading/error states, POST /api/v1/llm/ask with Bearer token, LLM-specific 401/403 messages, backend errors for disabled LLM, show answer and metadata, no API key in UI, README + prompt-log.

**Cursor output summary:**
- Added **Ask LLM** section in `index.html` (textarea, button, loading, error, answer + metadata).
- `app.js`: `askLLM()` → `POST /api/v1/llm/ask` with `{ message }` and Bearer token when stored; `context: "llm"` for dedicated 401/403 copy.
- CSS for full-width panel below the league dashboard; disabled states while loading.
- README UI section: fourth panel, Ask LLM behavior, error table, link to env setup.

**Files changed:**
- `web/static/index.html`
- `web/static/app.js`
- `web/static/styles.css`
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Optional: add `POST /api/v1/llm/ask` to Postman collection.

---

## Prompt 66 — Fix Ask LLM frontend request/loading

**User prompt:**
> Fix Ask LLM: button not sending POST /api/v1/llm/ask, no loading state. Wire listener after DOM ready, validate textarea, try/catch/finally, button "Asking...", error mapping 401/403/400/503, README unchanged, prompt-log.

**Cursor output summary:**
- Root cause hardening: bind Ask LLM click handler in `bindEventListeners()` on `DOMContentLoaded` (not only at parse time); null-safe DOM lookups via `getLLMNodes()`.
- Dedicated `fetchLLMAsk()` — explicit `POST` with JSON body `{ message }`, `Content-Type`, and Bearer token from `localStorage` when present.
- Loading UX: disable button/textarea, show loading line, button text **Asking...**, duplicate-click guard, `finally` always restores **Ask LLM**.
- Errors: 401/403 fixed copy; 400/503 use backend `error`; other statuses → *LLM request failed*.
- `console.debug("[Ask LLM] POST …")` only (no tokens).

**Files changed:**
- `web/static/app.js`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Hard-refresh browser cache (`Ctrl+Shift+R`) if an old `app.js` was cached without the LLM panel wiring.

---

## Prompt 67 — Fix Ask LLM double JSON read

**User prompt:**
> Error: Failed to execute 'json' on 'Response': body stream already read

**Cursor output summary:**
- `fetchLLMAsk` parsed `res.json()` once for error detail, then called `res.json()` again on success — fixed to parse once and return the same object.

**Files changed:**
- `web/static/app.js`
- `docs/prompt-log.md`

---

## Prompt 68 — Fix response body double-read (follow-up)

**User prompt:**
> Still seeing: Failed to execute 'json' on 'Response': body stream already read

**Cursor output summary:**
- Added `readResponseJSON(res)` (`res.text()` + `JSON.parse` once).
- Refactored `fetchLLMAsk` and `fetchJSON` to use it.
- Cache-bust: `app.js?v=2` in `index.html`.

**Files changed:**
- `web/static/app.js`
- `web/static/index.html`
- `docs/prompt-log.md`

---

## Prompt 69 — LLM championship estimates before week 4

**User prompt:**
> Fix LLM pre-week-4 championship behavior: allow analytical estimates from standings/teams/matches; do not refuse; label as LLM estimate not official backend prediction; keep official predictions week 4+ only in context; update PromptBuilder tests, LeagueContextBuilder tests, llm-roadmap, prompt-log.

**Cursor output summary:**
- Rewrote `systemInstructionText`: removed instruction to refuse championship probability questions before week 4.
- Before week 4: LLM must estimate using full context (standings, played/remaining matches, attack/defense, etc.) and label as **LLM analytical estimate**.
- Week 4+ with `predictions_available`: may cite official backend `predictions` array; must not relabel as own estimate.
- `LeagueContextBuilder` unchanged — still omits championship predictions before week 4.
- Tests: `PromptBuilder` pre-week-4 allowance, no refusal phrases, official vs estimate distinction; `LeagueContextBuilder_BeforeWeek4_IncludesDataForAnalyticalEstimates`.
- `docs/llm-roadmap.md`: official backend predictions (week 4+) vs LLM analytical estimates (any week).

**Files changed:**
- `internal/llm/prompt_builder.go`
- `internal/llm/prompt_builder_test.go`
- `internal/llm/league_context_test.go`
- `docs/llm-roadmap.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Restart API after deploy so new system instructions apply to Gemini calls.

---

## Prompt 70 — Wire LLM config into Docker Compose and Helm

**User prompt:**
> Wire LLM into .env.example, docker-compose, Helm ConfigMap/Secret values; README for local/EC2/minikube enable, Google AI Studio key, not Cursor Pro; prompt-log; no real keys, no logging API key.

**Cursor output summary:**
- `.env.example`: full `LLM_*` block including empty `LLM_API_KEY=`; Google AI Studio link; Cursor Pro not runtime LLM.
- `docker-compose.yml`: passes all `LLM_*` env vars to `api` with defaults from `.env.example`.
- Helm: documented non-secret LLM in `values.yaml` / `values-dev.yaml` ConfigMap fields; `secret.llmApiKey` in Secret (templates already wired).
- README: **Enabling LLM** — local `.env`, Docker Compose restart, Helm `--set config.llmEnabled` + `secret.llmApiKey`; env table row for Ask LLM.

**Files changed:**
- `.env.example`
- `docker-compose.yml`
- `charts/league-api/values.yaml`
- `charts/league-api/values-dev.yaml`
- `charts/league-api/templates/secret.yaml`
- `README.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- After `LLM_ENABLED=true`, verify startup log shows `llm=enabled provider=gemini ...` without the API key value.

---

## Prompt 71 — Finalize Ask LLM tests and documentation

**User prompt:**
> Finalize tests and docs for Gemini Ask LLM: config, disabled client, context, prompt, Gemini httptest, POST /api/v1/llm/ask auth/validation; go test ./...; README overview/security/setup; update llm-roadmap to match implementation; prompt-log.

**Cursor output summary:**
- Added `internal/http/handler/llm_test.go` (handler unit tests: 503/400/502/504/200).
- Added `internal/http/response/llm_test.go`; extended `internal/http/v1/llm_test.go` (message too long, team_admin allowed).
- Extended `internal/service/llm_service_test.go` (provider failed mapping); tightened `llmprovider` factory test.
- Rewrote `docs/llm-roadmap.md` as **implemented** status (API shape, packages, env vars, test matrix).
- README LLM section: overview, auth requirement, security table, test coverage table, existing enable/local/Helm guides retained.

**Files changed:**
- `internal/http/handler/llm_test.go`
- `internal/http/response/llm_test.go`
- `internal/http/v1/llm_test.go`
- `internal/service/llm_service_test.go`
- `internal/llmprovider/factory_test.go`
- `README.md`
- `docs/llm-roadmap.md`
- `docs/prompt-log.md`

**Manual follow-up notes:**
- Run `go test ./...` before release; optional Postman entry for `POST /api/v1/llm/ask` still open.

---

## Prompt 72 — Postman collection: all endpoints

**User prompt:**
> Update docs/postman_collection. Include all endpoints.

**Cursor output summary:**
- Rewrote `docs/postman_collection.json` with full coverage: 5 ops, Auth (login super/team admin + me with token script), League (5), Matches (4), Teams (2), Predictions (1), LLM Ask (1).
- Collection Bearer `{{access_token}}`; public folders/requests use `noauth`; login test scripts set `access_token`.

**Files changed:**
- `docs/postman_collection.json`
- `docs/prompt-log.md`
