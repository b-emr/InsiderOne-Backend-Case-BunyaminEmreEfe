# Frontend implementation roadmap — League simulation UI

This document plans a minimal browser UI aligned with the Insider One case screenshots (4th / 5th week views). **No UI is implemented yet.** The backend API today is JSON-only; this roadmap defines how to add a static frontend and one aggregate endpoint without changing business rules.

## Goals (screenshot alignment)

The UI should present, on a single screen that updates after each action:

| Area | Purpose |
|------|---------|
| **League table** | Rank, team, played, W/D/L, GF, GA, GD, points |
| **Current week match results** | Fixtures and scores for the active week (or last completed week when season is over) |
| **Championship predictions** | Title probability % per team (after week 4) |
| **Next Week** | Simulate the next unplayed week |
| **Play All** | Simulate all remaining weeks in one action |

Optional later: inline edit of a match result (API already supports `PUT /api/v1/matches/{id}`).

## Recommended approach: static frontend served by Go

Keep the case backend-focused but allow demo in one origin:

- Serve files from `web/static/` via Chi (`FileServer` or `StripPrefix`).
- No React/Vite required for the case — vanilla HTML/CSS/JS keeps review simple.
- `app.js` calls the existing JSON API (or the proposed aggregate endpoint) and re-renders the DOM.

**Why static + Go embed/serve**

- Single `make run` starts API and UI.
- No CORS issues when UI and API share `http://localhost:8080`.
- Matches “frontend not required” while still matching screenshot flow for reviewers.

### Proposed file layout

```
web/static/
├── index.html    # Page structure: header, table, matches, predictions, actions
├── styles.css    # Layout similar to case (table + panels + primary buttons)
└── app.js        # fetch(), render helpers, button handlers, error states
```

`index.html` sections (top to bottom):

1. Title + current week label (`Week N of 4` or `Season complete`)
2. Action bar: **Next Week** | **Play All** (disabled while request in flight)
3. League table (`<table>`)
4. “Match results” panel for current week
5. “Championship predictions” panel

## Proposed aggregate endpoint (backend — future)

Today the UI would need 4–5 calls (`/league/table`, `/weeks/{week}/matches`, `/predictions`, etc.). For a clean screen refresh, add:

### `GET /api/v1/league/state`

**Purpose:** One response to paint the full screen after load or after Play / Play All.

**Suggested JSON shape (illustrative):**

```json
{
  "league": {
    "current_week": 3,
    "completed_weeks": 2,
    "is_complete": false,
    "display_week": 3
  },
  "table": [ /* []Standing */ ],
  "week_matches": [ /* []Match for display_week */ ],
  "predictions": {
    "available": false,
    "message": "Predictions available after week 4",
    "items": []
  }
}
```

| Field | Notes |
|-------|--------|
| `league` | From `LeagueService.State` + UI hints (`display_week`) |
| `table` | From `LeagueService.Table` |
| `week_matches` | Matches for `display_week` (see below) |
| `predictions` | From `PredictionService.Championship` when allowed; otherwise `available: false` |

**`display_week` rules (for match panel)**

- If season not complete: `current_week` (week being played / viewed).
- If `is_complete`: show week 4 (or last week with matches).

**Implementation note:** Add a thin handler + small service method that composes existing services — no new domain rules. Not implemented in the current codebase; UI phase 1 can use multiple endpoints until this exists.

## Mapping existing API (until aggregate exists)

| UI need | Endpoint |
|---------|----------|
| Standings | `GET /api/v1/league/table` |
| Week list | `GET /api/v1/weeks` |
| Week matches | `GET /api/v1/weeks/{week}/matches` |
| League progress | *No HTTP endpoint yet* — use `GET /api/v1/weeks` + match status heuristics, or implement `GET /api/v1/league/state` |
| Next week | `POST /api/v1/league/play-next-week` |
| Play all | `POST /api/v1/league/play-all` |
| Predictions | `GET /api/v1/predictions` |
| Reset (dev) | `POST /api/v1/league/reset` |

## Button behavior

### Next Week

1. User clicks **Next Week**.
2. `POST /api/v1/league/play-next-week`.
3. On success: refresh UI state (prefer `GET /api/v1/league/state`, or re-fetch table + week matches + predictions).
4. On error (e.g. no unplayed weeks): show message, leave table as-is.
5. Disable button during request; show loading indicator.

**Expected outcome:** One week of unplayed fixtures is simulated; league table and current-week results update.

### Play All

1. User clicks **Play All**.
2. `POST /api/v1/league/play-all`.
3. On success: refresh full state (table, final week matches, predictions if eligible).
4. On error: show message.
5. Disable both action buttons during request.

**Expected outcome:** All remaining weeks simulated in order; table shows final standings; predictions become available when `completed_weeks >= 4`.

### Button enablement (UI logic)

| State | Next Week | Play All |
|-------|-----------|----------|
| Season complete (`is_complete`) | Disabled | Disabled |
| Unplayed weeks remain | Enabled | Enabled |
| Request in flight | Disabled | Disabled |

## Championship predictions panel

| Condition | UI behavior |
|-----------|-------------|
| `completed_weeks < 4` | Show unavailable copy, e.g. “Championship predictions appear after week 4.” Hide percentages. |
| `completed_weeks >= 4` and season ongoing | `GET /api/v1/predictions` — list teams with `percentage` (sum ≈ 100). |
| `is_complete === true` | Show final percentages; highlight leader as **Champion** (highest % or rank-1 from table). Optional banner: “Season complete — {Team} leads the table.” |

**API errors:** If predictions return `503` or error body before week 4, treat as unavailable (do not crash the page).

**After league completion:** Predictions may still return Monte Carlo results over zero remaining fixtures (leader at 100%) — UI should prefer table rank-1 for “Champion” label and still show percentages if present.

## Styling notes (`styles.css`)

- Full-width league table with clear column headers (PL, W, D, L, GF, GA, GD, Pts).
- Card or bordered panel for match results and predictions.
- Primary buttons for **Next Week** and **Play All** (case uses prominent actions).
- Muted text for prediction-unavailable state.
- Responsive enough for demo (desktop-first is fine).

## `app.js` responsibilities

- `loadState()` — fetch aggregate or parallel fetches.
- `renderTable(standings)`, `renderMatches(matches)`, `renderPredictions(data)`.
- `playNextWeek()`, `playAll()` — POST then `loadState()`.
- Centralized `showError(message)` and `setLoading(true|false)`.
- No business logic duplicated (no local points calculation).

## Implementation phases

### Phase 0 — Documentation (current)

- [x] This roadmap (`docs/ui-roadmap.md`).
- [ ] Reviewer sign-off on scope.

### Phase 1 — Static shell (no new API)

- [ ] Add `web/static/index.html`, `styles.css`, `app.js`.
- [ ] Serve `web/static` from Chi in `cmd/api/main.go` (e.g. `GET /` → `index.html`).
- [ ] Load table + matches via existing endpoints; infer week from matches or hardcode week 1 for demo.
- [ ] Wire **Next Week** / **Play All** with refresh.

**Acceptance criteria**

- Page loads at `http://localhost:8080/`.
- Table renders after `GET /api/v1/league/table`.
- Buttons trigger correct POSTs and update the table without manual refresh.

### Phase 2 — Aggregate endpoint + predictions UX

- [ ] Implement `GET /api/v1/league/state` (handler + composer service).
- [ ] Switch `app.js` to single `loadState()` call.
- [ ] Implement predictions panel rules (unavailable / percentages / champion).
- [ ] Show `completed_weeks` and week label in header.

**Acceptance criteria**

- One GET paints full screen.
- Before week 4: predictions panel shows unavailable message only.
- After week 4 complete: percentages visible, sum ≈ 100%.
- After Play All with full season: champion/final state visible, action buttons disabled.

### Phase 3 — Polish (optional)

- [ ] Reset button for demos (`POST /api/v1/league/reset`).
- [ ] Match result inline edit.
- [ ] Loading skeletons and accessible button labels.
- [ ] Update README and Postman collection with `/league/state`.

## Testing checklist (manual)

1. `reset` → empty/zero table, week 1 matches scheduled.
2. **Next Week** × 4 → table updates each time; predictions hidden until week 4 completed.
3. At week 4 complete (with remaining unplayed matches if any): predictions visible.
4. **Play All** from mid-season → jumps to final table and disables buttons.
5. Completed season: champion callout matches table leader.

## Out of scope (for case)

- Authentication, WebSockets, SSR frameworks.
- Separate frontend deployment / CORS proxy.
- Changing simulation or standings rules in the UI layer.

## References

- Case PDF screens: week 4 view (table + matches, no predictions), week 5 view (predictions visible).
- Backend: `internal/http/v1/routes.go`, `internal/service/league_service.go`, `internal/service/prediction_service.go`.
- API collection: `docs/postman_collection.json`.
