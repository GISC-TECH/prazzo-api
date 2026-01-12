.PHONY: help build run docker-up docker-down docker-logs test clean migrate-up migrate-down seed seed-reset

# Default target
.DEFAULT_GOAL := help

# Variables
APP_NAME := prazzo-api
DOCKER_COMPOSE := docker-compose

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the Go application
	@echo "Building $(APP_NAME)..."
	@go build -o $(APP_NAME) cmd/server/main.go
	@echo "Build complete!"

run: ## Run the application locally
	@echo "Running $(APP_NAME)..."
	@go run cmd/server/main.go

test: ## Run tests
	@echo "Running tests..."
	@go test -v ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -t $(APP_NAME):latest .

docker-up: ## Start Docker containers
	@echo "Starting Docker containers..."
	@$(DOCKER_COMPOSE) up -d
	@echo "Containers started! API available at http://localhost:8080"

docker-down: ## Stop Docker containers
	@echo "Stopping Docker containers..."
	@$(DOCKER_COMPOSE) down

docker-restart: ## Restart Docker containers
	@echo "Restarting Docker containers..."
	@$(DOCKER_COMPOSE) restart

docker-logs: ## Show Docker logs
	@$(DOCKER_COMPOSE) logs -f api

docker-logs-all: ## Show all Docker logs
	@$(DOCKER_COMPOSE) logs -f

docker-clean: ## Remove Docker containers and volumes
	@echo "Cleaning Docker resources..."
	@$(DOCKER_COMPOSE) down -v
	@docker system prune -f

docker-shell: ## Access API container shell
	@docker exec -it prazzo-api sh

docker-db-shell: ## Access PostgreSQL shell
	@docker exec -it prazzo-postgres psql -U postgres -d prazzo

deps: ## Download Go dependencies
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

migrate-create: ## Create a new migration (usage: make migrate-create name=create_users)
	@echo "Creating migration: $(name)"
	@mkdir -p scripts/migrations
	@touch scripts/migrations/$(shell date +%Y%m%d%H%M%S)_$(name).up.sql
	@touch scripts/migrations/$(shell date +%Y%m%d%H%M%S)_$(name).down.sql

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -f $(APP_NAME)
	@rm -f coverage.out
	@rm -rf tmp/
	@echo "Clean complete!"

fmt: ## Format Go code
	@echo "Formatting code..."
	@go fmt ./...

lint: ## Run linter
	@echo "Running linter..."
	@golangci-lint run

dev: docker-up ## Start development environment
	@echo "Development environment started!"
	@echo "API: http://localhost:8080"
	@echo "PgAdmin: http://localhost:5050 (admin@prazzo.com / admin)"

prod-build: ## Build for production
	@echo "Building for production..."
	@CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags="-w -s" -o $(APP_NAME) cmd/server/main.go
	@echo "Production build complete!"

install-tools: ## Install development tools
	@echo "Installing tools..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "Tools installed!"

seed: ## Seed database with demo data
	@echo "Seeding database..."
	@go run scripts/seed.go

seed-reset: ## Reset and seed database (drops all collections first)
	@echo "Resetting and seeding database..."
	@go run scripts/seed.go --reset
