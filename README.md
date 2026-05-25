# Insider One Backend Case — Football League Simulation

Go backend and static browser UI for a 4-team, 6-week football league simulation (12 matches). The API persists fixtures and results in PostgreSQL, computes standings, and runs Monte Carlo championship predictions once week 4 has been played. A vanilla HTML/CSS/JS frontend at **http://localhost:8080** drives the demo without a separate frontend build step.

## Requirements

- Go 1.26+
- Docker & Docker Compose
- `psql` (for migrations)
- `curl` or [Postman](https://www.postman.com/) for API exploration

## Setup

### Option A — Full stack with Docker Compose (recommended)

Runs PostgreSQL and the API in containers. The UI is at **http://localhost:8080**.

```bash
# 1. Start postgres + api, wait for health, then run migrations (localhost:5433)
make compose-up

# 2. Verify endpoints
make compose-smoke

# Open the UI
open http://localhost:8080   # macOS; or visit in your browser
```

`compose-up` chains `migrate-up` after containers are healthy. Migrations still run from the **host** with `psql` (not inside the API process) so schema changes stay explicit and the API does not auto-migrate on every restart.

To run migrations alone (e.g. after pulling new SQL files):

```bash
make migrate-up
```

Equivalent manual commands:

```bash
docker compose up --build -d --wait
make migrate-up
make compose-smoke
```

View logs: `make compose-logs` · Stop stack: `make compose-down` · Status: `make compose-ps`

### Option B — Native Go API + Postgres in Docker

Use this when developing the Go code locally without rebuilding the API image.

```bash
# 1. Start PostgreSQL only (host port 5433)
make docker-up

# 2. Set database connection (required for migrate and run)
export DATABASE_URL="postgres://league:league@localhost:5433/league?sslmode=disable"

# 3. Apply migrations
make migrate-up

# 4. Build and run the API + static UI
make run
```

Optional: copy environment defaults for your shell or IDE:

```bash
cp .env.example .env
set -a && source .env && set +a
```

The Go API reads the **process environment only** — it does **not** open or parse a `.env` file itself. For local native runs, export variables from `.env` into your shell (or use your IDE). For Docker Compose, the `api` service loads `.env` via `env_file` (see below).

### How `.env` is used

| Context | Who reads `.env` | Notes |
|---------|------------------|--------|
| **Native `make run`** | You (`source .env` or IDE) | Copy [`.env.example`](.env.example) → `.env` (gitignored) |
| **Docker Compose `api`** | Compose `env_file: .env` + `environment` | Passes `LLM_*` (and overrides `DATABASE_URL` to `postgres:5432`) |
| **Compose variable substitution** | Compose (project root `.env`) | `${LLM_*}` and other vars in `docker-compose.yml` |
| **Host `make migrate-up`** | Your shell | Use host `DATABASE_URL` (`localhost:5433`) |

The `api` service sets `env_file: .env` (`required: false` so `docker compose up` still works before you copy `.env.example`). **DATABASE_URL** in the service `environment` block **overrides** any host-local value from `.env` so the container always uses `postgres:5432`.

### Database URLs: host vs Docker network

| Where the client runs | `DATABASE_URL` |
|-------------------------|----------------|
| Host (`psql`, `make migrate-up`, native `make run`) | `postgres://league:league@localhost:5433/league?sslmode=disable` |
| `api` container (docker-compose) | `postgres://league:league@postgres:5432/league?sslmode=disable` |

Postgres is published on host port **5433** (`5433:5432`) so local tools keep using `localhost:5433`. Containers on the compose network use the service name **`postgres`** and internal port **5432**.

Verify the server:

```bash
curl http://localhost:8080/health
curl http://localhost:8080/ping
curl http://localhost:8080/healthz
curl http://localhost:8080/version
curl http://localhost:8080/metrics
```

## Operational endpoints

Production-style HTTP endpoints for DevOps readiness (Track A). League API routes and the static UI are unchanged.

| Method | Path | Description |
|--------|------|-------------|
| GET | `/ping` | Plain-text liveness probe — returns `pong` |
| GET | `/healthz` | JSON readiness probe — use for **Kubernetes liveness/readiness probes** |
| GET | `/version` | JSON release metadata (`version`, `commit`, `build_time`) |
| GET | `/metrics` | **Prometheus** scrape endpoint (default Go/process metrics plus HTTP request counters and latency) |
| GET | `/health` | Legacy plain-text liveness check (`ok`) — kept for backward compatibility |

### `/healthz`

Returns `200` with `{"status":"ok"}` when the application is healthy. When a database connection is configured, the response also includes `"database":"ok"`. If the database ping fails, returns `503` with `"status":"error"` and `"database":"unavailable"`.

### `/version`

Metadata comes from, in order:

1. Environment variables `VERSION`, `COMMIT`, `BUILD_TIME` (optional for local dev)
2. Link-time `-ldflags` injected by `make build` (git short SHA and UTC build time)
3. Safe defaults: `dev`, `unknown`, `unknown`

### `/metrics`

Exposes Prometheus text format. Request metrics (`http_requests_total`, `http_request_duration_seconds`) are recorded by middleware with `method`, `path`, and `status` labels.

## Docker

The API ships with a multi-stage **Dockerfile** (Go builder + Alpine runtime). For local development, prefer **`make compose-up`** to run Postgres and the API together (see [Setup](#setup)).

The image:

- Runs as a non-root `app` user
- Includes the compiled binary, `web/static/` UI assets, and `migrations/` for operational use
- Exposes port **8080**
- Defines a **HEALTHCHECK** against `GET /healthz`
- Embeds `VERSION`, `COMMIT`, and `BUILD_TIME` at build time via `-ldflags`

`.env` is **not** copied into the image. Provide configuration at runtime with `-e` flags or your orchestrator (e.g. `DATABASE_URL`, `HTTP_ADDR`, `JWT_SECRET`).

### Build and run (API image only)

Use this when you want a standalone API container against Postgres on the host (not the full compose stack).

Prerequisites: PostgreSQL running (`make docker-up`) and migrations applied (`make migrate-up`).

```bash
# Build image (VERSION/COMMIT/BUILD_TIME from Makefile defaults or overrides)
make docker-build

# Run container on http://localhost:8080 (connects to Postgres on host port 5433)
make docker-run

# In another terminal — smoke test operational endpoints
make docker-test-smoke
```

Override build metadata:

```bash
make docker-build VERSION=1.0.0 COMMIT=abc123 BUILD_TIME=2026-05-23T12:00:00Z
```

Override runtime database URL:

```bash
DATABASE_URL='postgres://league:league@host.docker.internal:5433/league?sslmode=disable' make docker-run
```

Manual equivalent:

```bash
docker build \
  --build-arg VERSION=dev \
  --build-arg COMMIT=$(git rev-parse --short HEAD) \
  --build-arg BUILD_TIME=$(date -u +%Y-%m-%dT%H:%M:%SZ) \
  -t league-api:dev .

docker run --rm -p 8080:8080 \
  --add-host=host.docker.internal:host-gateway \
  -e DATABASE_URL='postgres://league:league@host.docker.internal:5433/league?sslmode=disable' \
  -e APP_ENV=development \
  -e JWT_SECRET='local-dev-only-jwt-secret-not-for-production' \
  -e JWT_EXPIRES_IN_MINUTES=60 \
  league-api:dev
```

## Helm (Kubernetes)

A Helm chart under [`charts/league-api`](charts/league-api) deploys the API to Kubernetes. **Track A** targets **minikube on an AWS EC2 instance**; the chart is environment-agnostic and works with any cluster once the image is available and PostgreSQL is reachable.

### Chart layout

| File | Purpose |
|------|---------|
| `Chart.yaml` | Chart metadata |
| `values.yaml` | Default values |
| `values-dev.yaml` | Dev/minikube: 1 replica, lower resources, `league-api.dev.local` |
| `values-prod.yaml` | Prod-style: 2 replicas, higher resources, TLS host placeholder |
| `templates/deployment.yaml` | Deployment with probes, securityContext, env from ConfigMap/Secret |
| `templates/service.yaml` | ClusterIP service (port 80 → container 8080) |
| `templates/ingress.yaml` | Configurable Ingress |
| `templates/configmap.yaml` | Non-secret config (`APP_ENV`, `HTTP_ADDR`, `SIMULATION_SEED`, `JWT_EXPIRES_IN_MINUTES`, …) |
| `templates/secret.yaml` | `DATABASE_URL`, `JWT_SECRET` (placeholders — override at install) |

Probes use **`GET /healthz`**. Labels follow `app.kubernetes.io/*` conventions.

### Local chart validation (no cluster required)

```bash
make helm-lint
make helm-template-dev
make helm-template-prod
```

### Deploy to Kubernetes (minikube / EC2 lab)

1. Build and load the image into minikube (example):

```bash
eval $(minikube docker-env)
make docker-build IMAGE_NAME=league-api IMAGE_TAG=dev
```

2. **Replace the placeholder `DATABASE_URL`** in `values-dev.yaml` (or override at install time) with a PostgreSQL URL reachable **from inside the cluster**, e.g.:

```text
postgres://league:YOUR_PASSWORD@postgres.default.svc.cluster.local:5432/league?sslmode=disable
```

3. Set **JWT** and database placeholders (do not commit real secrets). Dev defaults match [`.env.example`](.env.example):

```bash
helm upgrade --install league-api ./charts/league-api \
  -f ./charts/league-api/values-dev.yaml \
  --set secret.databaseUrl='postgres://league:YOUR_PASSWORD@postgres:5432/league?sslmode=disable' \
  --set secret.jwtSecret='local-dev-only-jwt-secret-not-for-production' \
  --set config.jwtExpiresInMinutes='60'
```

Or use `make helm-install-dev` after editing `values-dev.yaml` locally (keep private overrides out of git).

Production-style install (`values-prod.yaml` sets `APP_ENV=production` — **must** override the JWT placeholder):

```bash
helm upgrade --install league-api ./charts/league-api \
  -f ./charts/league-api/values-prod.yaml \
  --set secret.databaseUrl='postgres://league:YOUR_PASSWORD@postgres:5432/league?sslmode=disable' \
  --set-string secret.jwtSecret="$(openssl rand -base64 32)"
```

Use a private values file instead of `--set` when you prefer not to pass secrets on the command line.

4. Verify deployment (in-cluster):

```bash
kubectl get pods
kubectl rollout status deployment/league-api
kubectl get ingress -o wide
```

5. **Debug only** — `kubectl port-forward` is **not** the Track A public URL. Use it temporarily on EC2 to confirm the Service:

```bash
kubectl port-forward svc/league-api 8080:80
curl http://127.0.0.1:8080/ping
```

6. Remove:

```bash
make helm-uninstall
```

**Note:** Real secrets must not be committed. Use `--set secret.databaseUrl=...`, `--set secret.jwtSecret=...`, or a private values file for production credentials. Chart defaults are **placeholders only**.

For **production-like public access** on EC2, see [Track A — Public URL (Nginx reverse proxy)](#track-a--public-url-nginx-reverse-proxy) and [docs/evidence/public-url.md](docs/evidence/public-url.md).

## Track A — EC2 bootstrap (minikube)

Track A runs **minikube on a fresh Ubuntu EC2 instance** and later exposes the app through a public URL (Ingress). Terraform is not used yet; provisioning is manual.

The script [`scripts/ec2-bootstrap.sh`](scripts/ec2-bootstrap.sh) installs Docker, kubectl, Helm, and minikube, starts a local cluster with the **Docker driver**, and enables the **ingress** addon. It does **not** deploy the league API or run `helm install`.

Print local instructions (does not run the script on your laptop):

```bash
make ec2-bootstrap-docs
```

### EC2 instance sizing

| Requirement | Recommendation |
|-------------|----------------|
| CPUs | At least **2** (`MINIKUBE_CPUS=2`) |
| RAM | At least **~2 GB** free for minikube (`MINIKUBE_MEMORY=2200` MB default; try `1800` on tight hosts) |
| Instance type | `t3.small` (2 vCPU, 2 GiB) is a practical minimum; `t3.micro` is often too small |

### Security group (manual in AWS console)

| Port | Purpose | Guidance |
|------|---------|----------|
| **22** | SSH | Restrict to **your IP only** — never `0.0.0.0/0` for SSH in a demo |
| **80** | HTTP (Ingress demo) | Open to the world only when you need a public demo URL |
| **30000–32767** | NodePort range | Only if you expose services via NodePort instead of Ingress |

The bootstrap script does **not** modify AWS security groups or open firewall ports.

### Bootstrap steps (on the EC2 instance)

Validate script syntax before running (optional, on your laptop or EC2):

```bash
bash -n scripts/ec2-bootstrap.sh
```

On the EC2 instance:

```bash
# 1. SSH into EC2
ssh -i your-key.pem ubuntu@<ec2-public-ip>

# 2. Clone the repo
git clone <repo-url>
cd InsiderOne-Backend-Case-BunyaminEmreEfe

# 3. Make the script executable
chmod +x scripts/ec2-bootstrap.sh

# 4. Run bootstrap as ubuntu (not root). Optional env overrides:
./scripts/ec2-bootstrap.sh
# MINIKUBE_CPUS=2 MINIKUBE_MEMORY=2200 MINIKUBE_DRIVER=docker ./scripts/ec2-bootstrap.sh

# On small instances (e.g. tight memory), try:
# MINIKUBE_MEMORY=1800 ./scripts/ec2-bootstrap.sh

# 5. If this was the first run, log out and SSH back in (docker group), then re-run:
exit
ssh -i your-key.pem ubuntu@<ec2-public-ip>
cd InsiderOne-Backend-Case-BunyaminEmreEfe
./scripts/ec2-bootstrap.sh

# 6. Verify minikube
kubectl get nodes
minikube status
```

**Important:** Run the script as a normal user (`ubuntu`), not `sudo ./scripts/ec2-bootstrap.sh`. minikube with the **docker** driver must not run as root. If Docker is not available in the current shell, the script installs tooling and asks you to log out/in instead of using `sudo` for `minikube start`.

The script prints versions of `docker`, `kubectl`, `helm`, and `minikube` when finished.

### Cost cleanup (after the demo)

- **Stop or terminate** the EC2 instance when not in use.
- **Release** any unused Elastic IP (EIPs cost money when not attached).
- **Delete** orphaned EBS volumes in the AWS console if you terminated instances without deleting volumes.

Next manual steps (not part of this script): build/load the API image into minikube, deploy PostgreSQL, run migrations, then `helm upgrade --install` using [`charts/league-api`](charts/league-api).

### Track A — Public URL (Nginx reverse proxy)

After Helm deploy, the app is reachable **inside** the cluster via Ingress host **`league-api.dev.local`**. For a **public** demo URL on the EC2 public IP, use **Nginx on the EC2 host** — not `kubectl port-forward`.

**Final public URL:**

```text
http://<EC2_PUBLIC_IP>
```

**Traffic flow:**

```text
EC2 :80 (security group)
  → host Nginx (reverse proxy)
  → http://<minikube-ip> (ingress-nginx)
  → Kubernetes Ingress (Host: league-api.dev.local)
  → Service league-api
  → API pod :8080
```

1. Ensure the security group allows inbound **TCP 80**.
2. Get minikube’s ingress IP on EC2: `minikube ip`
3. Install and configure host Nginx:

```bash
sudo apt-get install -y nginx
```

Example site config (`/etc/nginx/sites-available/league-api`):

```nginx
server {
    listen 80 default_server;
    server_name _;

    location / {
        proxy_pass http://<minikube-ip>;
        proxy_set_header Host league-api.dev.local;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

```bash
sudo ln -sf /etc/nginx/sites-available/league-api /etc/nginx/sites-enabled/league-api
sudo nginx -t && sudo systemctl reload nginx
```

4. Verify (see [docs/evidence/public-url.md](docs/evidence/public-url.md) for evidence templates):

```bash
# Ingress
kubectl get ingress -o wide

# Through minikube ingress IP (Host header required)
curl -H "Host: league-api.dev.local" "http://$(minikube ip)/ping"

# Through host Nginx on EC2
curl http://localhost/ping

# From your laptop (public)
curl "http://<EC2_PUBLIC_IP>/ping"
```

`kubectl port-forward` remains useful for **debugging** only; it is **not** part of the final Track A public exposure method.

## CI/CD (GitHub Actions)

Workflow: [`.github/workflows/ci.yml`](.github/workflows/ci.yml) · Evidence: [`docs/evidence/ci-cd-ghcr.md`](docs/evidence/ci-cd-ghcr.md)

### Continuous integration (automated)

| Stage | When | What happens |
|-------|------|----------------|
| **CI** | Every PR and push to `main` / `v*` tags | `go test`, Docker build, Trivy scan |
| **Image push** | Push to `main` or `v*` tag only (not PRs) | Publishes `ghcr.io/<owner>/insider-league-api:latest` (+ `:sha`) to **GHCR** |

- **Pull requests** run CI only — **no** GHCR push.
- Image push uses the built-in `GITHUB_TOKEN` (no long-lived registry secret for public GHCR).
- **Public demo URL:** [http://51.20.68.60/ping](http://51.20.68.60/ping) (EC2 Nginx → minikube ingress).

| Trigger | Image push to GHCR |
|---------|-------------------|
| `pull_request` | No |
| Push to `main` | Yes (`:latest` + `:sha`) |
| Tag `v*` | Yes (`:tag` + `:sha`) |

### Deployment (manual)

**CD to EC2/minikube is manual for now.** After CI pushes a new image to GHCR, a maintainer SSHs to the Track A EC2 instance and runs Helm.

**Why not GitHub Actions SSH deploy?** Opening SSH to GitHub-hosted runners would weaken the security model. The EC2 security group keeps **SSH (port 22) restricted to the maintainer IP** only. Automatic deploy from Actions is intentionally not enabled.

**Future CD options** (not implemented):

- **GitHub self-hosted runner** on EC2 (deploy without exposing SSH to the public internet)
- **GitOps** with **Argo CD** or **Flux** (cluster pulls desired state from git)

### Pipeline steps

1. **Go test** — `actions/setup-go` reads the version from `go.mod`; runs `go mod download` and `go test ./...`.
2. **Docker build** — `docker/build-push-action` builds from the repo root `Dockerfile` with build args `VERSION`, `COMMIT`, `BUILD_TIME`.
3. **Trivy scan** — official `aquasec/trivy` container scans the locally built image before push; fails on **CRITICAL** and **HIGH** severities (`--ignore-unfixed`).
4. **GHCR push** — only on push to `main` or version tags; uses `GITHUB_TOKEN` (no long-lived secrets).

### GHCR image naming

```text
ghcr.io/<owner>/insider-league-api:<git-sha>    # every build
ghcr.io/<owner>/insider-league-api:latest       # main branch only
ghcr.io/<owner>/insider-league-api:<tag>        # version tags only (e.g. v1.0.0)
```

Dependabot (`.github/dependabot.yml`) opens weekly update PRs for GitHub Actions and Go modules.

### Local CI equivalents

```bash
make ci-local          # go mod download + go test ./...
make docker-scan-local # docker build + Trivy scan (requires Trivy CLI)
```

### Manual deploy to EC2 / minikube (Helm)

Prerequisites: CI has pushed `ghcr.io/b-emr/insider-league-api:latest`, minikube is running on EC2, Postgres service **`league-postgres`** is reachable from the cluster, and your IP is allowed for SSH in the security group.

```bash
ssh -i your-key.pem ubuntu@<EC2_PUBLIC_IP>

cd ~/InsiderOne-Backend-Case-BunyaminEmreEfe
git pull
helm upgrade --install league-api ./charts/league-api \
  -f ./charts/league-api/values-dev.yaml \
  --set image.repository=ghcr.io/b-emr/insider-league-api \
  --set image.tag=latest \
  --set image.pullPolicy=Always \
  --set secret.databaseUrl='postgres://league:league@league-postgres:5432/league?sslmode=disable' \
  --set secret.jwtSecret='<JWT_SECRET>'
kubectl rollout restart deployment/league-api
kubectl rollout status deployment/league-api
```

Replace `<JWT_SECRET>` with your real signing secret (never commit it). To enable Ask LLM on the cluster, add `--set config.llmEnabled=true --set secret.llmApiKey='<gemini-key>'` (key from [Google AI Studio](https://aistudio.google.com/apikey); not Cursor Pro). Optional smoke test on the EC2 host (via Nginx): `curl -fsS http://localhost/ping`.

Public access uses **host Nginx → minikube ingress** (see [Track A — Public URL](#track-a--public-url-nginx-reverse-proxy)). From your laptop: `curl http://<EC2_PUBLIC_IP>/ping`.

## League rules

| Rule | Value |
|------|--------|
| Teams | 4 |
| Weeks | 6 |
| Matches per week | 2 |
| Total matches | 12 |
| Each team per week | Plays exactly once |
| Each pair per season | Plays exactly twice |
| Consecutive rematches | Same pair never plays in back-to-back weeks |

Fixtures are generated in Go (`domain.GenerateSchedule`) on reset when no valid schedule exists. `domain.ValidateSchedule` and `domain.ValidateStoredFixtures` enforce the rules above.

## Web UI

Open **http://localhost:8080** after `make run`. The page loads league state from `GET /api/v1/league/state` and renders three league panels plus an **Ask LLM** section:

| Panel | Content |
|-------|---------|
| **League Table** | Standings (PTS, P, W, D, L, GD) in backend rank order — click a team row to open team details |
| **Match Results** | Latest played week — 2 matches with scores; empty at week 0 with “No matches played yet.” |
| **Championship Predictions** | Title probabilities or season-end champion |
| **Ask LLM** | Natural-language questions about the current league (requires login; backend `LLM_ENABLED=true`) |

### Login and session

A compact **login panel** appears below the page title (no registration flow).

| State | UI |
|-------|-----|
| Logged out | Email + password fields and **Login** |
| Logged in | Signed-in email, role (and `team_id` for `team_admin`), **Logout** |

**On login:** `POST /api/v1/auth/login` → `access_token` saved in `localStorage` (`league_access_token`) and user info in `league_user`.

**On page load:** if a token exists, the UI calls `GET /api/v1/auth/me` with `Authorization: Bearer`. Invalid or expired tokens are removed from `localStorage`.

**On logout:** token and cached user info are cleared.

**Protected actions** send the Bearer header when a token is present:

- `POST /api/v1/league/play-next-week`
- `POST /api/v1/league/play-all`
- `POST /api/v1/league/reset`
- `PUT /api/v1/teams/{id}` (team **Save** in the modal)
- `POST /api/v1/llm/ask` (**Ask LLM** button)

**Error messages (API-driven):**

| Status | Message shown in the UI |
|--------|-------------------------|
| **401** | *Please login to perform this action.* |
| **403** | *You do not have permission for this action.* |

**Next Week**, **Play All**, **Reset League**, and the team **Save** button stay **visible for everyone** — the backend enforces roles. Example: log in as `arsenal.admin@league.local` / `user1234` to edit Arsenal only; `superadmin@league.local` / `user1234` for league controls.

Demo accounts: see [Demo users](#demo-users-local-authentication-seed) below.

### Buttons

- **Next Week** (under Match Results) — calls `POST /api/v1/league/play-next-week`, simulates the next unplayed week, then refreshes the page state. Disabled while a request is in flight or when the season is complete.
- **Play All** (under League Table) — calls `POST /api/v1/league/play-all`, simulates every remaining week in order, then refreshes. Disabled while a request is in flight or when the season is complete.
- **Reset League** (under Championship Predictions) — calls `POST /api/v1/league/reset`, clears all results, returns to week 0 with zeroed standings, and reloads state from `GET /api/v1/league/state`. All three action buttons are disabled while any request is in flight; **Reset League** stays enabled when the season is complete so you can start over.

After a successful reset, the UI shows **Week 0 of 6**, “No matches played yet.” in the match panel, zeroed league table rows, and the predictions unavailable message (*Predictions will be available after week 4.*). **Play All** and **Next Week** are re-enabled.

### Week progression

- **`current_week`** is the latest **completed** week (0–6). Week 0 means no week has been played yet.
- Each week has exactly **2 matches** (each of the 4 teams plays once per week).
- The first **Next Week** plays week 1 and sets `current_week` to 1; the UI shows those 2 results.
- The season finishes only after week 6 (`is_finished: true`); **Next Week** and **Play All** do not create extra matches beyond week 6.

### Predictions

- **Before week 4 is played** (`current_week < 4`): the predictions panel shows *Predictions will be available after week 4.*
- **Immediately after week 4 is played** (`current_week >= 4`, season ongoing or finished): Monte Carlo title percentages per team.
- **Season finished** (after week 6): the final champion is shown prominently; predictions remain visible when available.

### Team details and edit

- Click any row in the **League Table** to open a team detail modal.
- The UI calls `GET /api/v1/teams/{id}` using `team_id` from the league state standings.
- The modal shows loading and error states while fetching.
- **Read-only:** `id`, `name`, standing statistics, and fixtures.
- **Editable:** only `attack_power` and `defense_power` (range 1–100).
- **Save** sends `PUT /api/v1/teams/{id}` with `{ "attack_power": N, "defense_power": N }` only, then refreshes the team detail and league state.
- Backend validation errors (invalid range, unsupported fields) are shown in the modal.

### Ask LLM panel

Below the three league panels, **Ask LLM** provides:

- A **textarea** for the user question
- **Ask LLM** button — `POST /api/v1/llm/ask` with `{ "message": "..." }` and `Authorization: Bearer <token>` when a token is stored
- **Loading** state while the request is in flight (button and textarea disabled)
- **Answer** area with the model response text
- **Metadata** line when returned: provider, model, `current_week`, and whether championship predictions were included in context

The UI never references or displays a Gemini API key (the key stays on the server).

| Status | Message in the Ask LLM panel |
|--------|----------------------------|
| **401** | *Please login to ask the LLM.* |
| **403** | *You do not have permission to use this feature.* |
| **503** / **502** / **504** / other | Backend `error` message (e.g. *LLM feature is disabled* when `LLM_ENABLED=false`) |

Log in first, then set `LLM_ENABLED=true` and `LLM_API_KEY` in `.env` (see [LLM feature](#llm-feature-ask-llm)) to receive real answers.

Static assets live in `web/static/` (`index.html`, `styles.css`, `app.js`). See [docs/ui-roadmap.md](docs/ui-roadmap.md) for UI design notes and acceptance criteria.

## LLM feature (Ask LLM)

**Ask LLM** lets authenticated users ask natural-language questions about the current league. Answers are grounded in **server-built league context** (standings, matches, team strengths, optional official predictions after week 4) and generated by **Google Gemini** via a provider-agnostic Go client. There is **no** separate LLM container.

Design and implementation notes: [docs/llm-roadmap.md](docs/llm-roadmap.md).

| Topic | Behavior |
|-------|----------|
| **Authentication** | **Required** — `Authorization: Bearer <JWT>` on every `POST /api/v1/llm/ask`; `super_admin` and `team_admin` both allowed; missing/invalid token → **401** |
| **API** | `POST /api/v1/llm/ask` — body `{"message":"..."}`; response includes `answer`, `provider`, `model`, `current_week`, `used_predictions` (no internal prompt) |
| **Service flow** | Validate message → `LeagueContextBuilder` → `PromptBuilder` → `llm.Client.Complete` → metadata |
| **Gemini provider** | `LLM_PROVIDER=gemini` → `generativelanguage.googleapis.com/v1beta/models/{LLM_MODEL}:generateContent` with `x-goog-api-key` header |
| **Official predictions** | Backend Monte Carlo % in context only from **week 4+** (same rule as `GET /api/v1/predictions`). Before week 4, the model may still give **labeled LLM analytical estimates** from standings and match data. |
| **UI** | **Ask LLM** panel on the home page (`web/static`) — Bearer token from login; never embeds an API key |
| **Default** | `LLM_ENABLED=false` — endpoint returns **503** until enabled and configured |

### Security

| Rule | Detail |
|------|--------|
| **API key** | `LLM_API_KEY` only on the server (`.env` or Helm Secret). Never in git, frontend, or API responses. |
| **Logging** | Startup logs `llm=enabled provider=gemini model=...` via `LLMConfig.LogSummary()` — **never** the API key. |
| **Startup** | `LLM_ENABLED=true` without `LLM_API_KEY` → process exits with a clear error. |
| **Runtime LLM** | Use a key from [Google AI Studio](https://aistudio.google.com/apikey). **Cursor Pro** is not the application’s LLM API. |
| **Grounding** | System prompt instructs the model to use only provided JSON context; pre-week-4 title % must be labeled as LLM estimates. |

### Tests (`go test ./...`)

| Area | Location |
|------|----------|
| LLM config defaults / API key required | `internal/config` |
| `DisabledClient` | `internal/llm` |
| `LeagueContextBuilder` | `internal/llm` |
| `PromptBuilder` | `internal/llm` |
| Gemini client (httptest) | `internal/llm/gemini` |
| `LLMService` | `internal/service` |
| `LLMHandler` + route auth/validation | `internal/http/handler`, `internal/http/v1` |
| Client factory | `internal/llmprovider` |

### Enabling LLM (configuration)

The runtime LLM is **Google Gemini** via `LLM_API_KEY`. Create a key in [Google AI Studio](https://aistudio.google.com/apikey). **Cursor Pro** (or any IDE assistant subscription) is **not** used as the application’s LLM API — only the Gemini key you configure in env/Helm.

#### Local (native `make run` or Docker Compose)

1. Copy [`.env.example`](.env.example) to `.env` (gitignored).
2. Set:

```bash
LLM_ENABLED=true
LLM_API_KEY=<your-gemini-api-key-from-google-ai-studio>
```

Other defaults (`LLM_PROVIDER=gemini`, `LLM_MODEL=gemini-2.5-flash`, `LLM_TIMEOUT_SECONDS=20`, `LLM_MAX_PROMPT_CHARS=1000`) are already in `.env.example`.

3. **Native run** — export env then start the API:

```bash
set -a && source .env && set +a
make run
```

4. **Docker Compose** — the `api` service loads `.env` via `env_file` and passes all `LLM_*` variables (see `docker-compose.yml`). Restart after changing `.env`:

```bash
docker compose up -d --build api
docker compose logs api | head -5   # expect llm=enabled provider=gemini ... (never the API key)
```

If `LLM_ENABLED=true` and `LLM_API_KEY` is empty, the API **exits at startup** with a clear error.

#### EC2 / minikube (Helm)

Non-secret LLM settings live in the chart **ConfigMap** (`config.llmEnabled`, `config.llmProvider`, `config.llmModel`, `config.llmTimeoutSeconds`, `config.llmMaxPromptChars`). The Gemini key is **`secret.llmApiKey`** only (Kubernetes Secret — never commit a real key to git).

Example dev install with Ask LLM enabled:

```bash
helm upgrade --install league-api ./charts/league-api \
  -f ./charts/league-api/values-dev.yaml \
  --set image.repository=ghcr.io/b-emr/insider-league-api \
  --set image.tag=latest \
  --set secret.databaseUrl='postgres://league:league@league-postgres:5432/league?sslmode=disable' \
  --set secret.jwtSecret='local-dev-only-jwt-secret-not-for-production' \
  --set config.llmEnabled=true \
  --set secret.llmApiKey='<your-gemini-api-key>'
```

Prefer a **private values file** (gitignored) instead of `--set secret.llmApiKey=...` on the command line. Leave `config.llmEnabled=false` (default) to keep Ask LLM returning **503** without calling Gemini.

### Ask LLM (`POST /api/v1/llm/ask`)

Requires `Authorization: Bearer <access_token>` (any authenticated user).

**Request:**

```http
POST /api/v1/llm/ask
Authorization: Bearer <access_token>
Content-Type: application/json

{"message": "Who is top of the table and why?"}
```

| Field | Rules |
|-------|--------|
| `message` | Required, trimmed, max length `LLM_MAX_PROMPT_CHARS` (default 1000) |

**Success (200):**

```json
{
  "answer": "Arsenal lead on points with ...",
  "provider": "gemini",
  "model": "gemini-2.5-flash",
  "current_week": 3,
  "used_predictions": false
}
```

**Examples (curl):**

```bash
# 1) Login
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"superadmin@league.local","password":"user1234"}' \
  | jq -r .access_token)

# 2) Ask (requires LLM_ENABLED=true and LLM_API_KEY in .env)
curl -s -X POST http://localhost:8080/api/v1/llm/ask \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"message":"Summarize the current league standings."}'
```

When `LLM_ENABLED=false` (default), the endpoint returns **503** with `{"error":"LLM feature is disabled"}`.

## API endpoints (v1)

Base URL: `http://localhost:8080`

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/health` | — | Legacy liveness check (plain text `ok`) |
| POST | `/api/v1/auth/login` | — | Login with email/password; returns JWT |
| GET | `/api/v1/auth/me` | Bearer | Current user from JWT |
| GET | `/ping` | — | Liveness probe (`pong`) |
| GET | `/healthz` | — | Readiness probe (JSON; includes database status when configured) |
| GET | `/version` | — | Release metadata |
| GET | `/metrics` | — | Prometheus metrics |
| POST | `/api/v1/league/reset` | super_admin | Clear results, reset to week 0 |
| GET | `/api/v1/league/state` | — | Frontend aggregate: standings, week matches, predictions, champion |
| GET | `/api/v1/league/table` | — | League standings |
| POST | `/api/v1/league/play-next-week` | super_admin | Simulate the next unplayed week |
| POST | `/api/v1/league/play-all` | super_admin | Simulate all remaining weeks |
| GET | `/api/v1/matches` | — | List all matches |
| GET | `/api/v1/weeks` | — | List week numbers with fixtures |
| GET | `/api/v1/weeks/{week}/matches` | — | Matches for a week |
| PUT | `/api/v1/matches/{id}` | — | Edit a match result (recalculates standings) |
| GET | `/api/v1/predictions` | — | Championship probabilities (after week 4 complete) |
| GET | `/api/v1/teams/{id}` | — | Team profile, current standing, and all fixtures for that team |
| PUT | `/api/v1/teams/{id}` | Bearer | Update `attack_power` and `defense_power` (see authorization below) |
| POST | `/api/v1/llm/ask` | Bearer | Ask a natural-language question about the league (requires `LLM_ENABLED=true`) |

### Authentication and authorization

Send a JWT on protected routes:

```http
Authorization: Bearer <access_token>
```

Obtain a token with `POST /api/v1/auth/login`. Tokens are signed with `JWT_SECRET` (HMAC HS256) and include `sub`, `email`, `role`, and `team_id` (for `team_admin`).

| HTTP status | When |
|-------------|------|
| **401 Unauthorized** | Missing/invalid `Authorization` header, invalid or expired JWT |
| **403 Forbidden** | Valid JWT but the user’s role does not allow the action |

**Public (no JWT):** all `GET` league/match/prediction/team read endpoints, `PUT /api/v1/matches/{id}`, and `POST /api/v1/auth/login`.

**Protected rules (enforced in middleware and, for team updates, in the service layer):**

| Endpoint | Who may call |
|----------|----------------|
| `POST /api/v1/league/reset` | `super_admin` only |
| `POST /api/v1/league/play-next-week` | `super_admin` only |
| `POST /api/v1/league/play-all` | `super_admin` only |
| `PUT /api/v1/teams/{id}` | `super_admin` — any team; `team_admin` — only their own `team_id`; others → **403** |
| `POST /api/v1/llm/ask` | Any authenticated user (`super_admin` or `team_admin`) |

The static UI may show action buttons to everyone; the API still returns **401** or **403** when the caller is not allowed. Clients should surface those errors to the user.

### Team detail and edit

`GET /api/v1/teams/{id}` returns:

- Team fields from the database (`id`, `name`, `attack_power`, `defense_power`)
- Current calculated standing (same rules as the league table)
- All matches involving the team (played and scheduled)

`PUT /api/v1/teams/{id}` accepts **only**:

```json
{ "attack_power": 80, "defense_power": 73 }
```

- Rejects unknown JSON fields with **400**
- Validates `attack_power` and `defense_power` are between **1** and **100**
- Does not allow editing name, standings, or any derived statistics
- Returns the same shape as `GET /api/v1/teams/{id}` on success

Standings in `GET /api/v1/league/state` and `GET /api/v1/league/table` include `team_id` on each row for UI navigation.

### League state response (`GET /api/v1/league/state`)

| Field | Meaning |
|-------|---------|
| `current_week` | Latest completed week (0–6) |
| `is_finished` | `true` only after week 6 is fully played |
| `standings` | All 4 teams with `team_id`, points, W/D/L, GD |
| `current_week_matches` | 2 played matches for `current_week`; empty at week 0 |
| `predictions.available` | `true` when `current_week >= 4` |
| `champion` | Set when `is_finished` is true |

## Regression verification

Automated checks (run with `make test`):

| Area | Tests |
|------|--------|
| Fixture rules | `internal/domain/schedule_test.go` — 100 seeds validated |
| Week progression | `internal/service/league_service_progression_test.go` — 6 weeks, 2 matches/week, predictions at week 4 |
| Reset | Week 0, empty matches, predictions hidden |
| Play All | Stops at 12 matches / week 6 |
| Team API | GET/PUT strength validation |
| Auth / authorization | `internal/http/v1/authz_test.go`, `internal/service/authz_test.go` — 401/403 on protected routes |
| Simulator | Deterministic seed, attack/defense influence |

Manual UI checklist (http://localhost:8080):

1. **Login** as `superadmin@league.local` / `user1234` → panel shows signed-in user; reload page → session restored via `/auth/me`.
2. **Logout** → token cleared; **Next Week** without login → *Please login to perform this action.*
3. **Reset League** → Week 0 of 6, empty match panel, zeroed table, predictions unavailable.
4. **Next Week** × 6 → each step shows 2 results; header advances; table updates.
5. After week 3 → predictions hidden. After week 4 → predictions visible immediately.
6. **Play All** from week 0 → season completes at week 6; action buttons disabled.
7. Click a **League Table** row → team detail modal; edit `attack_power` / `defense_power` and **Save** → detail and table refresh.
8. Log in as `arsenal.admin@league.local` → edit Arsenal OK; edit another team → *You do not have permission for this action.*

Live API smoke (after `make run`):

```bash
export BASE_URL="http://localhost:8080"
curl -X POST "$BASE_URL/api/v1/league/reset"
curl "$BASE_URL/api/v1/league/state"   # current_week: 0
curl -X POST "$BASE_URL/api/v1/league/play-next-week"  # repeat through week 4 for predictions
curl "$BASE_URL/api/v1/teams/1"
curl -X PUT "$BASE_URL/api/v1/teams/1" -H "Content-Type: application/json" -d '{"attack_power":80,"defense_power":73}'
```

## Sample `curl` commands

```bash
export BASE_URL="http://localhost:8080"
export DATABASE_URL="postgres://league:league@localhost:5433/league?sslmode=disable"

# Health
curl "$BASE_URL/health"

# Login (demo password: user1234 — see Demo users section)
curl -X POST "$BASE_URL/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"email":"superadmin@league.local","password":"user1234"}'

# Save token from login response, then:
export TOKEN="<access_token from login>"
curl "$BASE_URL/api/v1/auth/me" -H "Authorization: Bearer $TOKEN"

# Reset league (super_admin only)
curl -X POST "$BASE_URL/api/v1/league/reset" -H "Authorization: Bearer $TOKEN"

# League state (UI aggregate)
curl "$BASE_URL/api/v1/league/state"

# League table
curl "$BASE_URL/api/v1/league/table"

# Play next week (super_admin only)
curl -X POST "$BASE_URL/api/v1/league/play-next-week" -H "Authorization: Bearer $TOKEN"

# Play all remaining weeks (super_admin only)
curl -X POST "$BASE_URL/api/v1/league/play-all" -H "Authorization: Bearer $TOKEN"

# Matches
curl "$BASE_URL/api/v1/matches"

# Predictions (available after week 4 has been played: current_week >= 4)
curl "$BASE_URL/api/v1/predictions"

# Team detail (profile + standing + fixtures)
curl "$BASE_URL/api/v1/teams/1"

# Update team strength (Bearer required; team_admin only own team)
curl -X PUT "$BASE_URL/api/v1/teams/1" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"attack_power":80,"defense_power":73}'
```

Typical API flow: `POST /league/reset` → `play-next-week` (repeat up to 6 times) or `play-all` → `GET /league/table` → after week 4 is played, `GET /predictions` returns title percentages.

### Reset behavior

`POST /api/v1/league/reset`:

- Clears all match results (`status = scheduled`, goals `NULL`)
- Resets `league_state` to week 0 with zero completed weeks
- Keeps all teams unchanged
- Preserves the existing 12-match schedule when present **and valid** (6 weeks × 2 matches); otherwise generates a new valid 6-week schedule (`SIMULATION_SEED`)
- After reset, `GET /api/v1/league/state` returns `current_week: 0`, empty `current_week_matches`, and zeroed standings
- Predictions remain unavailable until week 4 has been played (`current_week >= 4`)

Import [`docs/postman_collection.json`](docs/postman_collection.json) for all API endpoints (operations, auth, league, matches, teams, predictions, LLM). Run **Login (super admin)** first to set `{{access_token}}` (`{{base_url}}` defaults to `http://localhost:8080`).

## Architecture

Layered design with constructor-based dependency injection from `cmd/api/main.go`:

| Layer | Package | Responsibility |
|-------|---------|----------------|
| **Domain** | `internal/domain` | Models, standings calculation, pure business rules |
| **Repository** | `internal/repository`, `internal/repository/postgres` | Persistence interfaces and PostgreSQL implementations |
| **Service** | `internal/service` | League, match, prediction, team, and UI aggregate orchestration |
| **Simulation** | `internal/simulation` | Strength-based, seeded match outcome generator |
| **HTTP** | `internal/http`, `internal/http/v1`, `internal/http/handler` | Router, routes, thin handlers (no business logic) |

Request flow: **HTTP handler → service → repository → PostgreSQL**. Standings and predictions are computed in domain/service layers from stored match data; handlers do not embed business rules.

```
POST /api/v1/league/play-next-week
  → LeagueService.PlayNextWeek
  → Simulator (per fixture) → MatchRepository.UpdateResult
  → LeagueRepository.UpdateState

GET /api/v1/league/state
  → LeagueUIComposer.AggregateState
  → LeagueService + MatchService + PredictionService
```

See [docs/architecture.md](docs/architecture.md) for a deeper layer-by-layer description.

## Database schema and migrations

SQL migrations live in `migrations/` and are applied with `make migrate-up` (or `make migrate` when `DATABASE_URL` is set). Migrations are **not** run automatically on API startup.

| Migration | Purpose |
|-----------|---------|
| `000001_init.up.sql` | `teams`, `matches`, `league_state` tables and seed teams |
| `000002_seed_fixtures.up.sql` | Placeholder (fixtures generated on reset) |
| `000003_six_week_league.up.sql` | 6-week league constraints |
| `000004_week_zero.up.sql` | `current_week` default 0, range 0–6 |
| `000005_team_power.up.sql` | Rename strength columns to `attack_power` / `defense_power` (1–100) |
| `000006_users.up.sql` | `users` table and 5 seeded demo accounts (bcrypt hashes) |

Core tables:

- **`teams`** — name, `attack_power` / `defense_power` ratings (1–100)
- **`matches`** — week, home/away teams, goals, `scheduled` / `played` status
- **`league_state`** — single row tracking `current_week`, `completed_weeks`, `is_complete`
- **`users`** — `email`, `password_hash` (bcrypt), `role`, optional `team_id` for `team_admin`

Useful ad-hoc queries and schema notes: [docs/sql.md](docs/sql.md).

## Configuration

Startup loads env vars in [`internal/config`](internal/config/config.go). Missing **optional** values log warnings (for example `HTTP_ADDR not set, using default :8080`). Missing **required** values fail fast with a clear error (no silent production defaults for secrets).

| Variable | Required | Default (non-production) | Description |
|----------|----------|---------------------------|-------------|
| `DATABASE_URL` | Yes when `APP_ENV=production` | `postgres://league:league@localhost:5433/league?sslmode=disable` | PostgreSQL DSN |
| `JWT_SECRET` | Yes when `APP_ENV=production` | Local dev placeholder (not logged in full) | HMAC secret for JWT — **never** auto-defaults in production |
| `HTTP_ADDR` | No | `:8080` | API listen address |
| `APP_PORT` | No | — | If `HTTP_ADDR` unset, listen on `:APP_PORT` |
| `APP_ENV` | No | `local` | `production` enforces required `DATABASE_URL` and `JWT_SECRET` |
| `JWT_EXPIRES_IN_MINUTES` | No | `60` | Access token lifetime |
| `SIMULATION_SEED` | No | `42` | Fixture/simulation seed |
| `VERSION` / `COMMIT` / `BUILD_TIME` | No | `dev` / `unknown` / `unknown` | `GET /version` metadata |
| `LLM_ENABLED` | No | `false` | Master switch for Ask LLM |
| `LLM_PROVIDER` | No | `gemini` | Provider id (only `gemini` reserved for now) |
| `LLM_MODEL` | No | `gemini-2.5-flash` | Gemini model id in the generateContent URL path |
| `LLM_API_KEY` | Yes when `LLM_ENABLED=true` | (empty) | Gemini API key (`x-goog-api-key`) — **never** commit or log |
| `LLM_TIMEOUT_SECONDS` | No | `20` | Outbound Gemini HTTP client timeout |
| `LLM_MAX_PROMPT_CHARS` | No | `1000` | Max user message length for `PromptBuilder` |

When `LLM_ENABLED=true` and `LLM_API_KEY` is missing, the process **fails at startup** with a clear error. Startup logs show `llm=disabled` or `llm=enabled provider=...` — never the API key.

`LOG_LEVEL` is used by the Helm chart only; the Go API does not read it.

Copy [`.env.example`](.env.example) to `.env` for local development (never commit `.env`).

### Validate Docker Compose env wiring

```bash
cp -n .env.example .env   # optional; compose works without .env (api uses in-file DATABASE_URL override)
docker compose config      # inspect merged api environment
docker compose up --build -d
docker compose logs api | head -20   # expect config warnings if .env omitted; no secret values in logs
curl -sf http://localhost:8080/ping
curl -sf http://localhost:8080/healthz
```

### JWT deployment

| Environment | `JWT_SECRET` | `JWT_EXPIRES_IN_MINUTES` | `APP_ENV` |
|-------------|--------------|---------------------------|-----------|
| Local native (`make run`) | From shell / `.env` (placeholder in `.env.example`) | `60` (default) | `development` |
| Docker Compose (`make compose-up`) | From `.env` via `env_file` + `LLM_*` in `environment` | From `.env` or default `60` | From `.env` or default `local` |
| Helm dev (`values-dev.yaml`) | Secret `JWT_SECRET` — placeholder in chart | ConfigMap `60` | `development` |
| Helm prod (`values-prod.yaml`) | **Override** `CHANGE_ME_USE_STRONG_JWT_SECRET` at install | ConfigMap `60` | `production` |
| Ask LLM (any) | `LLM_API_KEY` in `.env` or `secret.llmApiKey` — **never commit** | ConfigMap `LLM_*` when using Helm | `LLM_ENABLED=false` by default |

**Local (native API):**

```bash
cp .env.example .env
set -a && source .env && set +a
make migrate-up
make run
```

**Docker Compose** — copy `.env.example` to `.env`; Compose loads it for the `api` service (`DATABASE_URL` still overridden to `postgres:5432`):

```bash
cp .env.example .env
make compose-up
```

**Helm** — render manifests to verify JWT env wiring (no cluster required):

```bash
helm template league-api ./charts/league-api -f ./charts/league-api/values-dev.yaml \
  | grep -E 'JWT_SECRET|JWT_EXPIRES_IN_MINUTES'
```

Never commit real production `JWT_SECRET` values. Rotating the secret invalidates existing access tokens.

### Demo users (local authentication seed)

Migration `000006_users.up.sql` seeds **5** users for upcoming JWT auth ([docs/auth-roadmap.md](docs/auth-roadmap.md)). The database stores **bcrypt password hashes only** — never plaintext passwords.

**Shared demo password (local testing only):** `user1234`

| Email | Role | Team |
|-------|------|------|
| `superadmin@league.local` | `super_admin` | — |
| `arsenal.admin@league.local` | `team_admin` | Arsenal |
| `chelsea.admin@league.local` | `team_admin` | Chelsea |
| `liverpool.admin@league.local` | `team_admin` | Liverpool |
| `mancity.admin@league.local` | `team_admin` | Manchester City |

`team_id` is resolved from seeded team names in `000001_init.up.sql` (Arsenal, Chelsea, Liverpool, Manchester City). Use the UI login panel or `POST /api/v1/auth/login` after migrations are applied.

## Project layout

```
cmd/api/                       Composition root (config, DB, wiring, server)
internal/domain/               Domain models and standings logic
internal/repository/           Repository interfaces
internal/repository/postgres/  PostgreSQL implementations
internal/service/              Application services
internal/simulation/           Match simulator
internal/http/                 Router, middleware, health, static file serving
internal/http/v1/              v1 route registration
internal/http/handler/         HTTP handlers
migrations/                    SQL migrations
web/static/                    Static frontend (HTML/CSS/JS)
docs/                          Architecture, SQL, UI roadmap, prompt history, Postman
```

## Development

```bash
export DATABASE_URL="postgres://league:league@localhost:5433/league?sslmode=disable"

make fmt      # gofmt + goimports
make test     # unit tests
make tidy     # go mod tidy
make build    # build binary to bin/league-api
make compose-up
make migrate-up
make compose-smoke
make helm-lint
make helm-template-dev
make ci-local
make docker-scan-local
make docker-build
make docker-run
make docker-test-smoke
```

## Documentation

| Document | Description |
|----------|-------------|
| [docs/project-summary-tr.md](docs/project-summary-tr.md) | **Türkçe** — proje özeti (mimari, auth, LLM, deploy, CI/CD) |
| [docs/architecture.md](docs/architecture.md) | Layer design and data flows |
| [docs/sql.md](docs/sql.md) | Schema overview and sample queries |
| [docs/ui-roadmap.md](docs/ui-roadmap.md) | Static UI goals, panels, and acceptance criteria |
| [docs/auth-roadmap.md](docs/auth-roadmap.md) | Authentication & authorization design (pre-implementation) |
| [docs/llm-roadmap.md](docs/llm-roadmap.md) | Ask LLM / Gemini feature design and implementation status |
| [docs/prompt-log.md](docs/prompt-log.md) | Cursor prompt history for this case |
| [docs/postman_collection.json](docs/postman_collection.json) | Postman collection (ops + v1, auth, LLM) |
| [charts/league-api/](charts/league-api/) | Helm chart for Kubernetes deployment |
| [scripts/ec2-bootstrap.sh](scripts/ec2-bootstrap.sh) | Track A EC2 minikube bootstrap script |
| [docs/evidence/ec2-bootstrap.md](docs/evidence/ec2-bootstrap.md) | EC2 minikube bootstrap evidence |
| [docs/evidence/public-url.md](docs/evidence/public-url.md) | Track A public URL / Nginx reverse proxy evidence |
| [docs/evidence/ci-cd-ghcr.md](docs/evidence/ci-cd-ghcr.md) | CI/CD, GHCR, and Helm deployment evidence |
| [.github/workflows/ci.yml](.github/workflows/ci.yml) | GitHub Actions CI (test, build, scan, GHCR push) |

## AI-assisted development

Prompt history for Cursor-assisted work is recorded in [`docs/prompt-log.md`](docs/prompt-log.md).

## License

Case submission for Insider One.
