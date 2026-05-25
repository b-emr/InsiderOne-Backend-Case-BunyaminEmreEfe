# LLM feature roadmap — "Ask LLM"

Design document for adding a Gemini-powered **Ask LLM** capability to the football league simulation. **No application code is implemented in this step** — this file defines architecture, auth, context, safety rules, and a phased implementation plan.

## Goals

- Let **authenticated** users ask natural-language questions about the current league state.
- Use **Google Gemini** as the first LLM provider, behind a **provider-agnostic** Go interface.
- Ground every answer in **server-built league context** (standings, fixtures, results, team ratings) — not open-web knowledge.
- Keep secrets and provider calls **on the backend only**.

## Non-goals

- A separate LLM microservice or extra Docker/Helm service.
- Exposing the Gemini API key to the static frontend.
- Role-based restrictions on who may ask (any logged-in user may ask).
- User registration or per-user LLM billing UI (v1).
- Letting the model invent exact win probabilities not supplied by the backend.

---

## Architecture

### Integrated into the existing Go backend

```
Browser (static UI)
    │  Authorization: Bearer <JWT>
    ▼
POST /api/v1/llm/ask  ──►  LLMHandler (thin)
                              │
                              ▼
                         LLMService
                              │
              ┌───────────────┼───────────────┐
              ▼               ▼               ▼
      LeagueContextBuilder   LLMProvider    config (LLM_ENABLED, keys, limits)
      (reuse league/match/   (interface)
       team/prediction svc)
              │
              ▼
      GeminiProvider (first impl) ──► Google Gemini API (HTTPS)
```

| Layer | Responsibility |
|-------|----------------|
| `internal/llm` or `internal/service/llm` | Provider interface, context DTO, prompt assembly |
| `internal/llm/gemini` | Gemini HTTP client (API key, model, timeout) |
| `internal/service` | `LLMService` — build context, call provider, validate response policy |
| `internal/http/handler` | `POST /api/v1/llm/ask` — decode body, auth middleware, map errors |
| `web/static` | "Ask LLM" panel — send prompt + Bearer token, show answer/errors |

### Provider-agnostic interface (sketch)

```go
// LLMProvider sends a system + user message bundle and returns text.
type LLMProvider interface {
    Complete(ctx context.Context, req CompletionRequest) (CompletionResponse, error)
}
```

- **First implementation:** `GeminiProvider` using the Gemini API (e.g. `generativelanguage.googleapis.com`).
- **Future:** swap or add providers without changing handler contracts.

### Suggested packages

| Package | Contents |
|---------|----------|
| `internal/llm` | `Provider` interface, shared types, prompt templates |
| `internal/llm/gemini` | Gemini REST/SDK adapter |
| `internal/service` | `LLMService`, `LeagueContextBuilder` |
| `internal/http/handler` | `LLMHandler` |
| `internal/config` | `LLM_ENABLED`, `GEMINI_API_KEY`, `LLM_REQUEST_TIMEOUT`, `LLM_MAX_PROMPT_CHARS` |

---

## Why not a separate LLM microservice?

| Reason | Detail |
|--------|--------|
| **Small application** | Single API process already serves league, auth, and static UI. |
| **Data locality** | Standings, matches, teams, and predictions are already loaded via existing repositories and services (`LeagueService`, `MatchService`, `TeamService`, `PredictionService`, `LeagueUIComposer`). |
| **Operational cost** | Avoids another container image, Helm release, service DNS, health probes, and cross-service auth for a thin wrapper around one HTTP call. |
| **Security surface** | One place to hold `GEMINI_API_KEY`, timeouts, and rate limits — no east-west secret distribution. |
| **Case scope** | Insider One case favors clear monolith boundaries with interfaces, not premature microservices. |

If traffic or model routing grows later, the **interface** allows extracting a provider worker without changing the public API contract.

---

## Authentication

| Rule | Behavior |
|------|----------|
| Endpoint | `POST /api/v1/llm/ask` |
| Auth | **Required** — same JWT middleware as `GET /api/v1/auth/me` and protected mutations |
| No token / invalid token | **401 Unauthorized** |
| Roles | **No distinction** — both `super_admin` and `team_admin` may ask |
| Frontend | Send `Authorization: Bearer <token>`; show login message on 401 (same pattern as league actions) |

LLM access is **not** tied to `team_id`; questions may concern any team or the whole league, using shared league context.

---

## Request and response (planned API)

### Request

```http
POST /api/v1/llm/ask
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "prompt": "Why is Arsenal top of the table?"
}
```

| Field | Rules |
|-------|--------|
| `prompt` | Required, non-empty, max length enforced server-side (see safety) |

### Response (success)

```json
{
  "answer": "Based on the current standings, ...",
  "model": "gemini-2.0-flash",
  "context_week": 4
}
```

### Response (LLM disabled / misconfigured)

```json
{
  "error": "LLM feature is disabled"
}
```

HTTP **503** or **501** (implementation choice) with a clear message — never an empty 500 without explanation.

---

## League context (sent on every request)

The backend **builds** context from live DB state on each ask (no stale client-side snapshot). Align with existing domain rules (`current_week` 0–6, predictions when `current_week >= 4`).

| Context block | Source | Notes |
|---------------|--------|--------|
| **Current week** | `LeagueService.State` / `LeagueAggregateState.CurrentWeek` | Latest **completed** week; week 0 = season not started |
| **League standings** | `LeagueService.Table` | All teams: rank, points, W/D/L, GD |
| **Current week matches** | `MatchService.ListByWeek(current_week)` when week > 0 | The 2 fixtures for the display week (played or scheduled) |
| **Played match results** | `MatchService.List` filtered `status = played` | Home/away, goals, week |
| **Remaining fixtures** | `MatchService.List` filtered `status = scheduled` | Future weeks still to play |
| **Teams** | `TeamRepository` (or list) | `id`, `name`, `attack_power`, `defense_power` |
| **Championship predictions** | `PredictionService.Championship` | **Only if** `current_week >= 4` (same rule as `GET /api/v1/predictions`); omitted from context before week 4 |
| **User prompt** | Request body | Appended as the user question after structured context |

### System instruction (behavioral)

The provider system message should instruct the model to:

- Answer **only** from the JSON/text context block provided.
- Say "I don't have that information in the current league data" when the context is insufficient.
- **Not** invent match results, standings, or probabilities.
- Keep answers concise and relevant to the football league demo.

### Official backend predictions vs LLM analytical estimates

| When | Backend `predictions` in context | Ask LLM behavior |
|------|----------------------------------|------------------|
| **`current_week` < 4** | Not included (`predictions_available: false`) | The LLM **may** answer championship probability questions using standings, played results, remaining fixtures, team `attack_power` / `defense_power`, and other context fields. It must **label** any percentage as an **LLM analytical estimate**, not an official backend probability. |
| **`current_week` >= 4** | Included when available (Monte Carlo from `PredictionService`, same as `GET /api/v1/predictions`) | The LLM may cite **official** backend percentages from the `predictions` array and must not relabel them as its own estimate. |

`GET /api/v1/predictions` and `PredictionService` availability rules are unchanged (week 4+ only). Only the **Ask LLM** prompt allows pre-week-4 **analytical** estimates.

`LeagueContextBuilder` may reuse `LeagueUIComposer` patterns but must include **full** played/scheduled match lists and all teams, not only the UI aggregate subset.

---

## Safety and configuration

| Rule | Implementation |
|------|----------------|
| **API key backend-only** | `GEMINI_API_KEY` read from environment; never in frontend, never in git |
| **Do not commit keys** | Document in `.env.example` as commented placeholders only |
| **Feature flag** | `LLM_ENABLED=false` by default; when false, endpoint returns clear error without calling Gemini |
| **Missing key** | If enabled but key empty, fail at startup or first request with explicit error (prefer startup log + 503 on ask) |
| **Prompt length limit** | `LLM_MAX_PROMPT_CHARS` (e.g. 500–1000); reject longer prompts with **400** |
| **Request timeout** | `LLM_REQUEST_TIMEOUT` (e.g. 30s) on context + Gemini HTTP client |
| **Grounded answers** | System prompt + post-check that answer does not contradict provided standings (optional v2: citation) |
| **Probabilities** | Before week 4: LLM estimates only, clearly labeled. Week 4+: may cite official `predictions` when present; must not claim official % without them |
| **Logging** | Log request id, user id, week, latency — **not** full prompts/responses in production if sensitive; never log API key |
| **Rate limiting** | Optional v2: per-user throttle to control Gemini cost |

### Environment variables (planned)

| Variable | Default | Description |
|----------|---------|-------------|
| `LLM_ENABLED` | `false` | Master switch |
| `GEMINI_API_KEY` | (empty) | Google AI Studio / Gemini API key |
| `GEMINI_MODEL` | `gemini-2.0-flash` (example) | Model id |
| `LLM_REQUEST_TIMEOUT` | `30s` | Client timeout |
| `LLM_MAX_PROMPT_CHARS` | `800` | Max user prompt length |

Helm/Docker: inject `GEMINI_API_KEY` via Secret; keep `LLM_ENABLED=false` in chart defaults until explicitly enabled in lab/prod.

---

## Frontend (planned)

- Add an **Ask LLM** section or modal on the existing static page (no new framework).
- Visible to all users; **401** if not logged in (same UX pattern as protected league buttons).
- Textarea + **Ask** button; loading and error states.
- Do not embed or expose any Gemini key in `app.js`.

---

## Implementation phases

### Phase 1 — Backend core

1. Extend `config.Load` with LLM env vars and warnings (mirror existing JWT/config patterns).
2. Define `LLMProvider` interface and `GeminiProvider`.
3. Implement `LeagueContextBuilder` + `LLMService.Ask(ctx, user, prompt)`.
4. Add `POST /api/v1/llm/ask` behind `Authenticate` middleware (no role middleware).
5. Table-driven tests: context builder at week 0 / 4, disabled LLM, prompt too long, mock provider.

### Phase 2 — UI

1. Ask panel in `web/static`, Bearer on submit.
2. Handle 401 / 503 / timeout messages.

### Phase 3 — Ops and docs

1. `.env.example` placeholders, README, Postman entry.
2. Optional: evidence doc under `docs/evidence/llm.md` after manual Gemini test.

---

## Testing strategy

| Area | Tests |
|------|--------|
| Context builder | Week 0 no predictions; week 4+ includes predictions; played vs scheduled split |
| Auth | 401 without token; 200 with valid team_admin and super_admin |
| Safety | Reject overlong prompt; disabled LLM returns stable error |
| Provider | Mock `LLMProvider` in service tests; optional integration test behind build tag |

---

## Related documents

- [auth-roadmap.md](auth-roadmap.md) — JWT and middleware patterns
- [ui-roadmap.md](ui-roadmap.md) — static UI conventions
- [architecture.md](architecture.md) — layer boundaries
