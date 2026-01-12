# Makefile for Top-Up Game API

.PHONY: help build run test clean docker-build docker-up docker-down migrate

# Variables
APP_NAME := topup-game
MAIN_PATH := ./cmd/api
DOCKER_COMPOSE := docker-compose
GO := go

# Colors for output
GREEN := \033[0;32m
NC := \033[0m

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "$(GREEN)%-20s$(NC) %s\n", $$1, $$2}'

# ==================== Development ====================

run: ## Run the application locally
	$(GO) run $(MAIN_PATH)

run-hot: ## Run with hot reload (requires air)
	air

build: ## Build the application
	$(GO) build -o bin/$(APP_NAME) $(MAIN_PATH)

test: ## Run tests
	$(GO) test -v -race -cover ./...

test-coverage: ## Run tests with coverage report
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html

lint: ## Run linter
	golangci-lint run ./...

fmt: ## Format code
	$(GO) fmt ./...

vet: ## Run go vet
	$(GO) vet ./...

clean: ## Clean build artifacts
	rm -rf bin/
	rm -f coverage.out coverage.html

# ==================== Docker ====================

docker-build: ## Build Docker image
	docker build -t $(APP_NAME):latest .

docker-up: ## Start all containers
	$(DOCKER_COMPOSE) up -d

docker-down: ## Stop all containers
	$(DOCKER_COMPOSE) down

docker-logs: ## View container logs
	$(DOCKER_COMPOSE) logs -f api

docker-dev: ## Start development environment with hot reload
	$(DOCKER_COMPOSE) up --build

docker-dev-down: ## Stop development environment
	$(DOCKER_COMPOSE) down

# ==================== Database ====================

migrate-up: ## Run database migrations
	goose -dir ./migrations postgres "$(DATABASE_URL)" up

migrate-down: ## Rollback last migration
	goose -dir ./migrations postgres "$(DATABASE_URL)" down

migrate-status: ## Check migration status
	goose -dir ./migrations postgres "$(DATABASE_URL)" status

migrate-create: ## Create new migration (usage: make migrate-create name=create_table)
	goose -dir ./migrations create $(name) sql

seed: ## Seed database with sample data
	$(GO) run ./cmd/seed

# ==================== Swagger ====================

swagger: ## Generate Swagger documentation
	swag init -g $(MAIN_PATH)/main.go -o ./docs/swagger

swagger-fmt: ## Format Swagger comments
	swag fmt

# ==================== Dependencies ====================

deps: ## Download dependencies
	$(GO) mod download

deps-update: ## Update dependencies
	$(GO) get -u ./...
	$(GO) mod tidy

deps-tidy: ## Tidy dependencies
	$(GO) mod tidy

# ==================== Production ====================

release: test lint build ## Build release version
	@echo "$(GREEN)Release build complete$(NC)"

deploy: docker-build ## Deploy to production
	docker push $(APP_NAME):latest
	# Add your deployment commands here