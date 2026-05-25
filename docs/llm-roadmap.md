# LLM feature roadmap — "Ask LLM"

Design and **implementation status** for the Gemini-powered **Ask LLM** capability in the football league simulation.

**Status:** Implemented (backend API, Gemini client, static UI panel, Docker Compose + Helm wiring).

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

---

## Architecture (as built)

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
      LeagueContextBuilder   llm.Client     config.LLM
      (llmwiring + services)  (gemini pkg)   (LLM_ENABLED, keys, limits)
              │
              ▼
      Gemini generateContent ──► Google Gemini API (HTTPS)
```

| Package | Responsibility |
|---------|----------------|
| `internal/config` | `LLMConfig` from `LLM_*` env vars |
| `internal/llm` | `Client`, `Request`, `Response`, `PromptBuilder`, `LeagueContextBuilder` |
| `internal/llm/gemini` | Gemini `generateContent` HTTP adapter |
| `internal/llmprovider` | `NewClient` factory (avoids import cycles) |
| `internal/llmwiring` | `NewLeagueContextBuilderFromServices` |
| `internal/service` | `LLMService.Ask` |
| `internal/http/handler` | `LLMHandler.Ask` |
| `web/static` | Ask LLM panel (Bearer token, no API key) |

---

## Authentication

| Rule | Behavior |
|------|----------|
| Endpoint | `POST /api/v1/llm/ask` |
| Auth | **Required** — `middleware.Authenticate` |
| No token / invalid token | **401 Unauthorized** |
| Roles | **No distinction** — `super_admin` and `team_admin` may ask |

---

## API (implemented)

### Request

```http
POST /api/v1/llm/ask
Authorization: Bearer <access_token>
Content-Type: application/json

{"message": "Why is Arsenal top of the table?"}
```

| Field | Rules |
|-------|--------|
| `message` | Required, trimmed, max `LLM_MAX_PROMPT_CHARS` (default 1000) |

### Response (success)

```json
{
  "answer": "Based on the current standings, ...",
  "provider": "gemini",
  "model": "gemini-2.5-flash",
  "current_week": 3,
  "used_predictions": false
}
```

Internal prompt text and `LLM_API_KEY` are **not** returned.

### HTTP errors

| Status | When |
|--------|------|
| **401** | Missing/invalid JWT |
| **400** | Empty/too-long `message`, invalid JSON |
| **503** | `LLM_ENABLED=false` |
| **502** | Gemini/provider failure |
| **504** | Provider timeout |

Startup fails if `LLM_ENABLED=true` and `LLM_API_KEY` is empty.

---

## League context

Built on each request from live services (no client snapshot).

| Context block | Source | Notes |
|---------------|--------|--------|
| **Current week** | `LeagueService.State` | Latest completed week |
| **League standings** | `LeagueService.Table` | Full table |
| **Current week matches** | `MatchService.ListByWeek` | When week > 0 |
| **Played / remaining** | `MatchService.List` | Played vs scheduled |
| **Teams** | `TeamRepository` | `attack_power`, `defense_power` |
| **Championship predictions** | `PredictionService.Championship` | **Only week 4+** in context (`predictions_available`) |

### Official backend predictions vs LLM analytical estimates

| When | Backend `predictions` in context | Ask LLM behavior |
|------|----------------------------------|------------------|
| **`current_week` < 4** | Omitted | LLM **may** estimate title odds from standings/strength/fixtures; must label as **LLM analytical estimate** |
| **`current_week` >= 4** | Official Monte Carlo % when available | May cite `predictions` array; not as own estimate |

`GET /api/v1/predictions` remains week 4+ only (unchanged).

---

## Safety and configuration

| Rule | Implementation |
|------|----------------|
| **API key backend-only** | `LLM_API_KEY` — Secret (Helm) or `.env`; never in UI or logs |
| **Feature flag** | `LLM_ENABLED=false` default |
| **Prompt limit** | `LLM_MAX_PROMPT_CHARS` |
| **Timeout** | `LLM_TIMEOUT_SECONDS` on Gemini HTTP client |
| **Probabilities** | Pre-week-4: LLM estimates only; week 4+: official % when in context |

### Environment variables

| Variable | Default | Description |
|----------|---------|-------------|
| `LLM_ENABLED` | `false` | Master switch |
| `LLM_PROVIDER` | `gemini` | Provider id |
| `LLM_MODEL` | `gemini-2.5-flash` | Gemini model id |
| `LLM_API_KEY` | (empty) | [Google AI Studio](https://aistudio.google.com/apikey) key — not Cursor Pro |
| `LLM_TIMEOUT_SECONDS` | `20` | HTTP timeout |
| `LLM_MAX_PROMPT_CHARS` | `1000` | Max user message length |

Docker Compose passes all `LLM_*` vars to the `api` service. Helm: non-secret → ConfigMap, `LLM_API_KEY` → Secret (`secret.llmApiKey`).

---

## Implementation phases (completed)

| Phase | Delivered |
|-------|-----------|
| **1 — Backend** | Config, `llm.Client`, Gemini adapter, context + prompt builders, `LLMService`, `POST /api/v1/llm/ask`, tests |
| **2 — UI** | Ask LLM panel in `web/static` |
| **3 — Ops** | `.env.example`, `docker-compose.yml`, Helm values, README |

Optional follow-ups: Postman collection entry, `docs/evidence/llm.md` manual test notes.

---

## Testing strategy (implemented)

| Area | Package / tests |
|------|-----------------|
| Config defaults | `internal/config` — `TestLoad_LLM*` |
| Disabled client | `internal/llm` — `TestDisabledClient_*` |
| League context | `internal/llm` — `TestLeagueContextBuilder_*` |
| Prompt builder | `internal/llm` — `TestPromptBuilder_*` |
| Gemini HTTP | `internal/llm/gemini` — httptest server |
| LLM service | `internal/service` — `TestLLMService_Ask_*` |
| HTTP handler | `internal/http/handler` — `TestLLMHandler_*` |
| Route + auth | `internal/http/v1` — `TestPOSTLLMAsk_*` |
| Factory | `internal/llmprovider` — `TestNewClient_*` |

Run: `go test ./...`

---

## Related documents

- [auth-roadmap.md](auth-roadmap.md) — JWT and middleware patterns
- [ui-roadmap.md](ui-roadmap.md) — static UI conventions
- [architecture.md](architecture.md) — layer boundaries
