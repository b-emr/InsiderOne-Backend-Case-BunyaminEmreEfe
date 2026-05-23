.PHONY: help build run test fmt lint tidy docker-up docker-down migrate

APP_NAME := league-api
CMD_PATH := ./cmd/api
BIN_DIR  := bin

help:
	@echo "Targets: build run test fmt tidy docker-up docker-down migrate"

build:
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(APP_NAME) $(CMD_PATH)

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
	@echo "Apply migrations manually, e.g.:"
	@echo "  psql \"$$DATABASE_URL\" -f migrations/000001_init.up.sql"
