.PHONY: help build run vet clean db-up db-down migrate-up migrate-down

help:
	@echo "Available commands:"
	@echo "  make db-up        - Start PostgreSQL in Docker"
	@echo "  make db-down      - Stop PostgreSQL (the data is kept)"
	@echo "  make migrate-up   - Apply all database migrations"
	@echo "  make migrate-down - Roll back the last migration"
	@echo "  make build        - Build the application binary"
	@echo "  make run          - Build and start the application"
	@echo "  make vet          - Run go vet"
	@echo "  make clean        - Remove the build artifacts"

db-up:
	@docker compose up -d --wait postgres

db-down:
	@docker compose stop postgres

migrate-up:
	@go run ./cmd/migrate up

migrate-down:
	@go run ./cmd/migrate down

build:
	@go build -o bin/api ./cmd/api

run: build
	@./bin/api

vet:
	@go vet ./...

clean:
	@rm -rf bin tmp
