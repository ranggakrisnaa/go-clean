.PHONY: help docker-build docker-up docker-down docker-logs docker-clean rebuild swagger migrate migrate-up migrate-down

help:
	@echo "Available commands:"
	@echo "  make docker-build      - Build Docker image"
	@echo "  make docker-up         - Start all services"
	@echo "  make docker-down       - Stop all services"
	@echo "  make docker-logs       - View container logs"
	@echo "  make docker-clean      - Remove containers and volumes"
	@echo "  make rebuild           - Rebuild and restart services"
	@echo "  make app-logs          - View app container logs"
	@echo "  make db-logs           - View database logs"
	@echo "  make redis-logs        - View Redis logs"
	@echo "  make kafka-logs        - View Kafka logs"
	@echo "  make swagger           - Generate Swagger documentation"
	@echo "  make migrate           - Run database migrations (up)"
	@echo "  make migrate-up        - Apply all migrations"
	@echo "  make migrate-down      - Rollback all migrations"
	@echo "  make migrate-version   - Show current migration version"
	@echo "  make migrate-create    - Create new migration files"
	@echo "  make test              - Run tests"
	@echo "  make build             - Build Go binary"
	@echo "  make run               - Build and run locally"

docker-build:
	docker-compose build --no-cache

docker-up:
	docker-compose up -d
	@echo "Services are starting up..."
	@sleep 5
	docker-compose ps

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

docker-clean:
	docker-compose down -v
	@echo "All containers and volumes removed"

rebuild: docker-clean docker-build docker-up

app-logs:
	docker-compose logs -f app

db-logs:
	docker-compose logs -f postgres-primary

redis-logs:
	docker-compose logs -f redis

kafka-logs:
	docker-compose logs -f kafka

# Database utilities
db-shell:
	docker-compose exec pgbouncer psql -h postgres-primary -U postgres -d golang_clean_architecture

redis-cli:
	docker-compose exec redis redis-cli

kafka-topics:
	docker-compose exec kafka kafka-topics --list --bootstrap-server localhost:9092

# Development commands
dev-up:
	docker-compose up -d postgres-primary redis kafka zookeeper rabbitmq
	@echo "Development dependencies started"

dev-down:
	docker-compose stop postgres-primary redis kafka zookeeper rabbitmq

test:
	go test -v -cover ./...

build:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o bin/web ./cmd/web

run: build
	./bin/web

# Swagger documentation
SWAG_BIN := $(shell go env GOPATH)/bin/swag

swagger: $(SWAG_BIN)
	$(SWAG_BIN) init -g cmd/web/main.go -o docs
	@echo "✅ Swagger documentation generated successfully"
	@echo "Visit http://localhost:3000/swagger/index.html to view API documentation"

$(SWAG_BIN):
	@echo "Installing swag..."
	go install github.com/swaggo/swag/cmd/swag@latest

swagger-fmt: $(SWAG_BIN)
	$(SWAG_BIN) fmt

# Database migration
MIGRATE_BIN := $(shell go env GOPATH)/bin/migrate
DB_HOST ?= localhost
DB_PORT ?= 5432
DB_USER ?= postgres
DB_PASSWORD ?= postgres
DB_NAME ?= golang_clean_architecture
DB_URL := "postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable"

$(MIGRATE_BIN):
	@echo "Installing golang-migrate..."
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

migrate-up: $(MIGRATE_BIN)
	$(MIGRATE_BIN) -path db/migrations -database $(DB_URL) up
	@echo "✅ Database migrations applied successfully"

migrate-down: $(MIGRATE_BIN)
	$(MIGRATE_BIN) -path db/migrations -database $(DB_URL) down
	@echo "✅ Database migrations rolled back"

migrate-force: $(MIGRATE_BIN)
	@read -p "Enter version to force: " version; \
	$(MIGRATE_BIN) -path db/migrations -database $(DB_URL) force $$version
	@echo "✅ Migration version forced"

migrate-version: $(MIGRATE_BIN)
	$(MIGRATE_BIN) -path db/migrations -database $(DB_URL) version

migrate-create: $(MIGRATE_BIN)
	@read -p "Enter migration name: " name; \
	$(MIGRATE_BIN) create -ext sql -dir db/migrations -seq $$name
	@echo "✅ Migration files created"

migrate: migrate-up

