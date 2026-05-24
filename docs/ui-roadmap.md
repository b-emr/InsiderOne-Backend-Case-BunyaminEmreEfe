# Frontend implementation roadmap — League simulation UI

This document describes the static browser UI for the Insider One case (4th / 5th week views). The backend serves JSON from `GET /api/v1/league/state`; the UI in `web/static/` renders league table, match results, and predictions without a frontend framework.

## Goals (screenshot alignment)

The UI should present, on a single screen that updates after each action:

| Area | Purpose |
|------|---------|
| **League table** | Rank, team, played, W/D/L, GF, GA, GD, points |
| **Current week match results** | The 2 played matches from the latest completed week (empty at week 0) |
| **Championship predictions** | Title probability % per team once week 4 has been played (`current_week >= 4`) |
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

1. Title + current week label (`Ready to start — Week 0 of 6`, `Week N of 6`, or `Season complete`)
2. Action bar: **Next Week** | **Play All** (disabled while request in flight)
3. League table (`<table>`)
4. “Match results” panel for current week
5. “Championship predictions” panel

## Aggregate endpoint (implemented)

`GET /api/v1/league/state` composes `LeagueService`, `MatchService`, and `PredictionService` for the static frontend.

**Response shape:**

```json
{
  "current_week": 0,
  "is_finished": false,
  "standings": [ /* []Standing — all zeros at week 0 */ ],
  "current_week_matches": [],
  "predictions": {
    "available": false,
    "message": "Predictions will be available after week 4",
    "items": []
  },
  "champion": null
}
```

| Field | Source |
|-------|--------|
| `current_week` | Latest **completed** week (0–6). 0 = no week played yet. |
| `is_finished` | `LeagueState.IsComplete` — true only after week 6 is fully played |
| `standings` | `LeagueService.Table` |
| `current_week_matches` | Played matches for `current_week` (empty when `current_week === 0`) |
| `predictions` | `PredictionService.Championship` when `current_week >= 4`; otherwise empty + message |
| `champion` | Table leader when `is_finished` is true |

**Display week for matches:** `current_week` (the latest completed week). At week 0 the match panel shows “No matches played yet.” After each **Next Week**, the UI shows that week’s 2 played results (e.g. “1st Week Match Result”).

**Team detail modal:** clicking a league table row opens `GET /api/v1/teams/{id}`. Only `attack_power` and `defense_power` are editable via `PUT /api/v1/teams/{id}`; name and standings remain read-only.

## Mapping existing API

| UI need | Endpoint |
|---------|----------|
| Full screen refresh | `GET /api/v1/league/state` **(preferred)** |
| Standings only | `GET /api/v1/league/table` |
| Week list | `GET /api/v1/weeks` |
| Week matches | `GET /api/v1/weeks/{week}/matches` |
| League progress | Included in `GET /api/v1/league/state` |
| Next week | `POST /api/v1/league/play-next-week` |
| Play all | `POST /api/v1/league/play-all` |
| Predictions | `GET /api/v1/predictions` |
| Team detail | `GET /api/v1/teams/{id}` |
| Team strength edit | `PUT /api/v1/teams/{id}` |
| Reset (dev) | `POST /api/v1/league/reset` |

## Button behavior

### Next Week

1. User clicks **Next Week**.
2. `POST /api/v1/league/play-next-week`.
3. On success: refresh UI state (prefer `GET /api/v1/league/state`, or re-fetch table + week matches + predictions).
4. On error (e.g. no unplayed weeks): show message, leave table as-is.
5. Disable button during request; show loading indicator.

**Expected outcome:** Exactly one week (2 matches) is simulated; `current_week` advances by 1; league table and match results update. The season ends only after week 6.

### Play All

1. User clicks **Play All**.
2. `POST /api/v1/league/play-all`.
3. On success: refresh full state (table, final week matches, predictions if eligible).
4. On error: show message.
5. Disable both action buttons during request.

**Expected outcome:** All remaining weeks simulated in order (up to week 6 only); table shows final standings; predictions become available when `current_week >= 4`.

### Button enablement (UI logic)

| State | Next Week | Play All |
|-------|-----------|----------|
| Season complete (`is_complete`) | Disabled | Disabled |
| Unplayed weeks remain | Enabled | Enabled |
| Request in flight | Disabled | Disabled |

## Championship predictions panel

| Condition | UI behavior |
|-----------|-------------|
| `current_week < 4` | Show unavailable copy: “Predictions will be available after week 4.” Hide percentages. |
| `current_week >= 4` and season ongoing | Monte Carlo title percentages per team (sum ≈ 100). |
| `is_finished === true` (after week 6) | Show final percentages; highlight leader as **Champion**. Action buttons disabled. |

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

## Implementation status (May 2026)

The roadmap below was written before implementation. Current status:

| Item | Status |
|------|--------|
| Static UI (`web/static/`) | Implemented |
| `GET /api/v1/league/state` | Implemented |
| 6-week progression (week 0 → 6) | Implemented |
| Next Week / Play All / Reset League buttons | Implemented |
| Predictions at `current_week >= 4` | Implemented |
| Team detail modal (`GET /api/v1/teams/{id}`) | Implemented |
| Team strength edit (`PUT /api/v1/teams/{id}`) | Implemented — `attack_power`, `defense_power` only |
| Match result inline edit in UI | Not implemented (API exists) |

Deviations from original plan:

- Header shows **Week N of 6** (not 4); season ends at week 6.
- Match results panel shows the **latest completed week** (empty at week 0), not upcoming fixtures.
- Predictions unlock **immediately after week 4 is played**, not after the full season.
- **Reset League** button lives under Championship Predictions (not a separate dev-only control).
- Team rows are **clickable**; strength edit is in a modal, not a separate page.

## Implementation phases

### Phase 0 — Documentation (current)

- [x] This roadmap (`docs/ui-roadmap.md`).

### Phase 1 — Static shell

- [x] Add `web/static/index.html`, `styles.css`, `app.js`.
- [x] Serve `web/static` from Chi in `cmd/api/main.go`.
- [x] Wire **Next Week** / **Play All** / **Reset League** with refresh.

### Phase 2 — Aggregate endpoint + predictions UX

- [x] Implement `GET /api/v1/league/state` (`LeagueUIComposer` + handler).
- [x] Switch `app.js` to single `loadState()` call.
- [x] Implement predictions panel rules (unavailable / percentages / champion).
- [x] Show week label in header (Week 0–6).

### Phase 3 — Polish

- [x] Reset button for demos (`POST /api/v1/league/reset`).
- [x] Team detail modal and strength edit.
- [ ] Match result inline edit in UI.
- [x] Update README and Postman collection.

## Testing checklist (manual)

1. `reset` → week 0, zero table, “No matches played yet.”, predictions unavailable.
2. **Next Week** × 6 → each step plays exactly 2 matches; table updates; `current_week` goes 1→6.
3. After **Next Week** at week 3: predictions still hidden. After week 4 is played: predictions visible immediately (do not wait for week 5).
4. **Play All** from week 0 or mid-season → stops at week 6; no extra matches.
5. Completed season: champion callout matches table leader; **Next Week** / **Play All** disabled.
6. Click team row → detail modal loads; **Save** updates strength and refreshes league state.

## Out of scope (for case)

- Authentication, WebSockets, SSR frameworks.
- Separate frontend deployment / CORS proxy.
- Changing simulation or standings rules in the UI layer.

## References

- Case PDF screens: week 4 view (table + matches, no predictions), week 5 view (predictions visible).
- Backend: `internal/http/v1/routes.go`, `internal/service/league_service.go`, `internal/service/prediction_service.go`.
- API collection: `docs/postman_collection.json`.
