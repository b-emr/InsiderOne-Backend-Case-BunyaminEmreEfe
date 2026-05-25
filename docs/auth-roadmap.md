# Authentication & authorization roadmap

Design document for adding JWT-based auth to the football league API and static UI. **No application code is implemented in this step** — this file defines scope, rules, and a phased implementation plan.

## Goals

- Protect mutating league operations with role-based access control.
- Keep read-only league data available without login (demo-friendly browsing).
- Avoid a registration flow — users are **seeded only**.
- Store passwords as **bcrypt hashes** only (never plaintext).
- Authenticate API requests with **JWT access tokens**.
- Keep the UI simple: add a **login/logout panel** only; do **not** hide buttons by role.

## Non-goals

- User self-registration or email verification.
- OAuth / social login.
- Refresh tokens (optional future enhancement; v1 uses access token only).
- Hiding UI controls per role (backend enforces; UI shows errors).

## User model

Exactly **5** seeded accounts:

| Username (example) | Role | Team binding |
|--------------------|------|----------------|
| `superadmin` | `super_admin` | none (all teams) |
| `arsenal_admin` | `team_admin` | Arsenal (team id 1) |
| `chelsea_admin` | `team_admin` | Chelsea (team id 2) |
| `liverpool_admin` | `team_admin` | Liverpool (team id 3) |
| `city_admin` | `team_admin` | Manchester City (team id 4) |

- **No registration endpoint** — accounts are created in SQL seed / migration only.
- Initial passwords are documented for local dev (e.g. `.env.example` placeholders) and rotated in real deployments.
- `team_admin` rows include `team_id` FK to `teams.id`; `super_admin` has `team_id = NULL`.

### Roles

| Role | Description |
|------|-------------|
| `super_admin` | Full league control and all team strength edits |
| `team_admin` | Read league data; edit **own** team `attack_power` / `defense_power` only |

## Password storage

- Hash with **bcrypt** (e.g. `golang.org/x/crypto/bcrypt`, cost 10–12).
- Database column: `password_hash TEXT NOT NULL` on `users` table.
- Never log passwords, never return hashes in API responses.
- Login compares `bcrypt.CompareHashAndPassword` against submitted password.

## JWT access tokens

### Login flow

1. Client `POST /api/v1/auth/login` with `{ "username", "password" }`.
2. Server validates credentials; on success returns:

```json
{
  "access_token": "<jwt>",
  "token_type": "Bearer",
  "expires_in": 3600,
  "user": {
    "id": 1,
    "username": "arsenal_admin",
    "role": "team_admin",
    "team_id": 1
  }
}
```

3. Client stores token (e.g. `sessionStorage` for the static UI).
4. Authenticated requests send `Authorization: Bearer <token>`.

### Token contents (claims)

Suggested claims (signed with `HS256` and server secret from env `JWT_SECRET`):

| Claim | Purpose |
|-------|---------|
| `sub` | user id |
| `username` | display / audit |
| `role` | `super_admin` or `team_admin` |
| `team_id` | optional; set for `team_admin` |
| `exp` | expiry (e.g. 1 hour) |
| `iat` | issued at |

### Logout

- **Frontend-only** for v1: clear stored token and stop sending `Authorization`.
- Optional `POST /api/v1/auth/logout` (no server-side session store in v1).

### Middleware

- `AuthMiddleware` parses JWT, attaches `UserContext` to `context.Context`.
- Public routes skip middleware (listed below).
- Protected routes require valid token; missing/invalid token → **401 Unauthorized**.
- Valid token but insufficient role/scope → **403 Forbidden**.

## Permission rules

### Unauthenticated (no token)

**Allowed (read-only):**

| Endpoint | Action |
|----------|--------|
| `GET /api/v1/league/state` | View aggregate UI state |
| `GET /api/v1/league/table` | View standings |
| `GET /api/v1/matches` | List matches |
| `GET /api/v1/weeks` | List weeks |
| `GET /api/v1/weeks/{week}/matches` | Week fixtures |
| `GET /api/v1/predictions` | Championship predictions |
| `GET /api/v1/teams/{id}` | Team detail |
| `POST /api/v1/auth/login` | Obtain token |
| Operational routes | `/ping`, `/healthz`, `/version`, `/metrics`, `/health` |

**Denied without login (401):** all mutating endpoints below unless noted.

### `team_admin`

**Allowed:**

- All unauthenticated read endpoints above.
- `PUT /api/v1/teams/{id}` **only when** `{id}` equals the user’s `team_id` and body contains only `attack_power` / `defense_power`.

**Denied (403 with clear message):**

| Endpoint | Reason |
|----------|--------|
| `POST /api/v1/league/play-next-week` | League simulation — super_admin only |
| `POST /api/v1/league/play-all` | League simulation — super_admin only |
| `POST /api/v1/league/reset` | League reset — super_admin only |
| `PUT /api/v1/teams/{id}` | **403** when `{id}` is not the admin’s team |
| `PUT /api/v1/matches/{id}` | Match edit — super_admin only (if exposed) |

### `super_admin`

**Allowed:**

- All read endpoints.
- `POST /api/v1/league/play-next-week`
- `POST /api/v1/league/play-all`
- `POST /api/v1/league/reset`
- `PUT /api/v1/teams/{id}` for **any** team (strength fields only, existing validation).
- `PUT /api/v1/matches/{id}` (if kept in scope for admins).

## HTTP error contract

Use existing JSON error envelope where possible:

| Status | When | Example message |
|--------|------|-----------------|
| **401** | Missing/invalid/expired token | `authentication required` |
| **403** | Authenticated but not permitted | `forbidden: only super_admin can play next week` |

The static UI must **surface the backend `message`** when a button action fails (e.g. team_admin clicks **Next Week** → show 403 text in the UI error area).

## API surface (planned)

| Method | Path | Auth | Notes |
|--------|------|------|-------|
| POST | `/api/v1/auth/login` | Public | Returns JWT |
| GET | `/api/v1/auth/me` | Bearer | Optional; returns current user |
| POST | `/api/v1/league/reset` | Bearer | super_admin |
| POST | `/api/v1/league/play-next-week` | Bearer | super_admin |
| POST | `/api/v1/league/play-all` | Bearer | super_admin |
| PUT | `/api/v1/teams/{id}` | Bearer | super_admin any team; team_admin own team |
| GET | `/*` (read routes) | Public | No token required |

## Database schema (planned)

New table `users`:

```sql
CREATE TABLE users (
    id            SERIAL PRIMARY KEY,
    username      TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role          TEXT NOT NULL CHECK (role IN ('super_admin', 'team_admin')),
    team_id       INT REFERENCES teams(id),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT team_admin_requires_team CHECK (
        (role = 'super_admin' AND team_id IS NULL) OR
        (role = 'team_admin' AND team_id IS NOT NULL)
    )
);
```

Seed migration inserts 5 users with bcrypt hashes generated offline or via a one-time setup script (hashes committed, not plaintext passwords).

## Backend implementation plan (future PRs)

Suggested packages (aligns with existing layering):

| Layer | Responsibility |
|-------|----------------|
| `internal/domain` | `User`, `Role`, permission helpers |
| `internal/repository` | `UserRepository` — get by username |
| `internal/service` | `AuthService` — login, password verify, JWT issue/parse |
| `internal/http/middleware` | JWT validation, context user |
| `internal/http/handler` | `AuthHandler` — login |
| `internal/http/handler` | Guard calls in league/team handlers or centralized `Authorize(action)` |

Handler pattern:

1. Parse request.
2. Read user from context (if route is protected).
3. `authz.RequireSuperAdmin(ctx)` or `authz.CanEditTeam(ctx, teamID)` → 403 on failure.
4. Call existing service methods unchanged where possible.

## Frontend plan (static UI)

### Add login/logout panel only

- Header area: username field, password field, **Login** button.
- When logged in: show `username (role)` and **Logout** (clear token).
- Store JWT in `sessionStorage` (or `localStorage` with documented tradeoff).

### Do not hide action buttons

- **Next Week**, **Play All**, **Reset League**, team **Save**, and table row clicks remain **visible for everyone**.
- Unauthorized clicks call the API; on **401/403**, display `error.message` from JSON response (existing error handling extended).

### Authenticated requests

```javascript
headers: {
  'Content-Type': 'application/json',
  ...(token && { Authorization: `Bearer ${token}` }),
}
```

### UX notes

- Read-only pages work without login (initial page load unchanged).
- After login, mutating actions include the token; failures show backend text (e.g. *forbidden: only super_admin can reset league*).

## Configuration (planned)

| Variable | Purpose |
|----------|---------|
| `JWT_SECRET` | HMAC signing key (required in prod) |
| `JWT_TTL_SECONDS` | Access token lifetime (default 3600) |

Document in `.env.example`; never commit real secrets.

## Testing plan (when implemented)

| Area | Tests |
|------|-------|
| Auth service | bcrypt verify, JWT round-trip, expired token |
| Middleware | 401 without token, valid Bearer |
| Handlers | team_admin own team PUT 200; other team 403; play-next-week 403 |
| super_admin | play-next-week 200, reset 200, any team PUT 200 |
| Public GET | league/state without auth 200 |

Table-driven HTTP handler tests with mocked `UserContext`.

## Security checklist

- [ ] bcrypt cost appropriate (≥10)
- [ ] JWT secret from env, strong in production
- [ ] Short access token TTL
- [ ] No password in logs or responses
- [ ] HTTPS in production (EC2 Nginx / Ingress TLS later)
- [ ] Rate-limit login endpoint (optional enhancement)

## Documentation & evidence (after implementation)

- Update `README.md` auth section and `.env.example`
- Extend `docs/postman_collection.json` with Login + Bearer examples
- Add `docs/evidence/auth.md` with sample 401/403 responses (optional)

## Implementation order

1. Migration + user seed (bcrypt hashes)
2. `AuthService` + login handler + JWT middleware
3. Protect league mutation routes (super_admin)
4. Protect team PUT (team scope)
5. UI login panel + Bearer header + error display
6. Tests + Postman + README

---

**Status:** design only — implementation not started.
