APP_NAME ?= league-api
BIN_DIR ?= bin
CMD_PATH ?= ./cmd/api
IMAGE_NAME ?= league-api
IMAGE_TAG ?= $(VERSION)

VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_TIME ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -X 'github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/version.Version=$(VERSION)' \
	-X 'github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/version.Commit=$(COMMIT)' \
	-X 'github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/version.BuildTime=$(BUILD_TIME)'

# Host-side DSN for psql/migrate against compose Postgres (published port 5433)
COMPOSE_DATABASE_URL ?= postgres://league:league@localhost:5433/league?sslmode=disable
SMOKE_BASE_URL ?= http://localhost:8080

HELM_CHART ?= charts/league-api
HELM_RELEASE ?= league-api
HELM_NAMESPACE ?= default

.PHONY: help build run test fmt lint tidy \
	docker-up docker-down migrate migrate-up \
	docker-build docker-run docker-test-smoke \
	compose-up compose-down compose-logs compose-ps compose-smoke \
	helm-lint helm-template-dev helm-template-prod \
	helm-install-dev helm-upgrade-dev helm-uninstall \
	ec2-bootstrap-docs ci-local docker-scan-local

help:
	@echo "Targets: build run test fmt tidy migrate migrate-up"
	@echo "         docker-up docker-down docker-build docker-run docker-test-smoke"
	@echo "         compose-up compose-down compose-logs compose-ps compose-smoke"
	@echo "         helm-lint helm-template-dev helm-template-prod helm-install-dev helm-upgrade-dev helm-uninstall"
	@echo "         ec2-bootstrap-docs ci-local docker-scan-local"

build:
	@mkdir -p $(BIN_DIR)
	go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(APP_NAME) $(CMD_PATH)

run: build
	./$(BIN_DIR)/$(APP_NAME)

test:
	go test ./...

fmt:
	gofmt -w .
	goimports -w .

tidy:
	go mod tidy

docker-up:
	docker compose up -d postgres

docker-down:
	docker compose down

compose-up:
	VERSION=$(VERSION) COMMIT=$(COMMIT) BUILD_TIME="$(BUILD_TIME)" \
		docker compose up --build -d --wait
	@$(MAKE) migrate-up

compose-down:
	docker compose down

compose-logs:
	docker compose logs -f

compose-ps:
	docker compose ps

migrate:
	@test -n "$$DATABASE_URL" || (echo "DATABASE_URL is required" && exit 1)
	psql "$$DATABASE_URL" -f migrations/000001_init.up.sql
	psql "$$DATABASE_URL" -f migrations/000002_seed_fixtures.up.sql
	psql "$$DATABASE_URL" -f migrations/000003_six_week_league.up.sql
	psql "$$DATABASE_URL" -f migrations/000004_week_zero.up.sql
	psql "$$DATABASE_URL" -f migrations/000005_team_power.up.sql
	psql "$$DATABASE_URL" -f migrations/000006_users.up.sql

migrate-up:
	@export DATABASE_URL="$${DATABASE_URL:-$(COMPOSE_DATABASE_URL)}"; \
	echo "Running migrations against $$DATABASE_URL"; \
	$(MAKE) migrate

docker-build:
	docker build \
		--build-arg VERSION=$(VERSION) \
		--build-arg COMMIT=$(COMMIT) \
		--build-arg BUILD_TIME="$(BUILD_TIME)" \
		-t $(IMAGE_NAME):$(IMAGE_TAG) \
		-t $(IMAGE_NAME):latest \
		.

docker-run:
	docker run --rm -p 8080:8080 \
		--add-host=host.docker.internal:host-gateway \
		-e HTTP_ADDR=:8080 \
		-e DATABASE_URL=$${DATABASE_URL:-postgres://league:league@host.docker.internal:5433/league?sslmode=disable} \
		-e APP_ENV=$${APP_ENV:-development} \
		-e JWT_SECRET=$${JWT_SECRET:-local-dev-only-jwt-secret-not-for-production} \
		-e JWT_EXPIRES_IN_MINUTES=$${JWT_EXPIRES_IN_MINUTES:-60} \
		$(IMAGE_NAME):$(IMAGE_TAG)

docker-test-smoke:
	@$(MAKE) compose-smoke SMOKE_BASE_URL=$(SMOKE_BASE_URL)

compose-smoke:
	@echo "Smoke testing $(SMOKE_BASE_URL) ..."
	@curl -sf $(SMOKE_BASE_URL)/ping | grep -q '^pong$$'
	@curl -sf $(SMOKE_BASE_URL)/healthz | grep -q '"status":"ok"'
	@curl -sf $(SMOKE_BASE_URL)/version | grep -q '"version"'
	@curl -sf $(SMOKE_BASE_URL)/metrics | grep -q '# HELP'
	@curl -sf $(SMOKE_BASE_URL)/api/v1/league/state | grep -q '"current_week"'
	@echo "Compose smoke tests passed."

helm-lint:
	helm lint $(HELM_CHART) -f $(HELM_CHART)/values-dev.yaml
	helm lint $(HELM_CHART) -f $(HELM_CHART)/values-prod.yaml

helm-template-dev:
	helm template $(HELM_RELEASE) $(HELM_CHART) -f $(HELM_CHART)/values-dev.yaml

helm-template-prod:
	helm template $(HELM_RELEASE) $(HELM_CHART) -f $(HELM_CHART)/values-prod.yaml

helm-install-dev:
	helm upgrade --install $(HELM_RELEASE) $(HELM_CHART) \
		-f $(HELM_CHART)/values-dev.yaml \
		--namespace $(HELM_NAMESPACE) \
		--create-namespace

helm-upgrade-dev:
	helm upgrade $(HELM_RELEASE) $(HELM_CHART) \
		-f $(HELM_CHART)/values-dev.yaml \
		--namespace $(HELM_NAMESPACE)

helm-uninstall:
	helm uninstall $(HELM_RELEASE) --namespace $(HELM_NAMESPACE)

ec2-bootstrap-docs:
	@echo "Track A — EC2 bootstrap (run ON a fresh Ubuntu 22.04/24.04 EC2 instance, NOT on your laptop):"
	@echo ""
	@echo "  bash -n scripts/ec2-bootstrap.sh   # syntax check (safe locally)"
	@echo ""
	@echo "  1. SSH into EC2 as ubuntu (not root)"
	@echo "  2. git clone <repo-url> && cd InsiderOne-Backend-Case-BunyaminEmreEfe"
	@echo "  3. chmod +x scripts/ec2-bootstrap.sh"
	@echo "  4. ./scripts/ec2-bootstrap.sh"
	@echo "  5. Log out and SSH back in if docker group was just added"
	@echo "  6. ./scripts/ec2-bootstrap.sh  # again to start minikube"
	@echo "  7. kubectl get nodes"
	@echo ""
	@echo "Optional env overrides:"
	@echo "  MINIKUBE_CPUS=2 MINIKUBE_MEMORY=2200 MINIKUBE_DRIVER=docker ./scripts/ec2-bootstrap.sh"
	@echo "  MINIKUBE_MEMORY=1800 ./scripts/ec2-bootstrap.sh   # small instances"
	@echo ""
	@echo "See README.md section 'Track A — EC2 bootstrap' for instance sizing and security groups."

ci-local:
	go mod download
	go test ./...

docker-scan-local: docker-build
	@command -v trivy >/dev/null 2>&1 || { echo "Install Trivy: https://aquasecurity.github.io/trivy/latest/getting-started/installation/"; exit 1; }
	trivy image --severity CRITICAL,HIGH --ignore-unfixed --exit-code 1 $(IMAGE_NAME):$(IMAGE_TAG)
