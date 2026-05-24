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

.PHONY: help build run test fmt lint tidy docker-up docker-down migrate docker-build docker-run docker-test-smoke

help:
	@echo "Targets: build run test fmt tidy docker-up docker-down migrate docker-build docker-run docker-test-smoke"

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
	docker compose up -d

docker-down:
	docker compose down

migrate:
	@test -n "$$DATABASE_URL" || (echo "DATABASE_URL is required" && exit 1)
	psql "$$DATABASE_URL" -f migrations/000001_init.up.sql
	psql "$$DATABASE_URL" -f migrations/000002_seed_fixtures.up.sql
	psql "$$DATABASE_URL" -f migrations/000003_six_week_league.up.sql
	psql "$$DATABASE_URL" -f migrations/000004_week_zero.up.sql
	psql "$$DATABASE_URL" -f migrations/000005_team_power.up.sql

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
		$(IMAGE_NAME):$(IMAGE_TAG)

docker-test-smoke:
	@echo "Smoke testing http://localhost:8080 ..."
	@curl -sf http://localhost:8080/ping | grep -q '^pong$$'
	@curl -sf http://localhost:8080/healthz | grep -q '"status":"ok"'
	@curl -sf http://localhost:8080/version | grep -q '"version"'
	@curl -sf http://localhost:8080/metrics | grep -q '# HELP'
	@echo "Smoke tests passed."
