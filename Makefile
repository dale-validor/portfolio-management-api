.PHONY: help setup dev dev-down infra-up test build run clean

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

setup: ## Setup development environment
	@echo "🚀 Setting up development environment..."
	go mod tidy
	@if [ ! -f .env ]; then cp .env.example .env; echo ".env file created"; fi

dev: ## Start development environment
	@echo "🚀 Starting development environment..."
	docker-compose -f docker/docker-compose.dev.yml up --build

dev-down: ## Stop development environment
	@echo "🛑 Stopping development environment..."
	docker-compose -f docker/docker-compose.dev.yml down

infra-up: ## Start only infrastructure (PostgreSQL)
	@echo "🗄️  Starting infrastructure..."
	docker-compose -f docker/docker-compose.dev.yml up -d postgres

test: ## Run tests
	@echo "🧪 Running tests..."
	go test -v ./...

build: ## Build the application
	@echo "🔨 Building application..."
	go build -o bin/portfolio-service ./cmd/portfolio-service

run: ## Run service locally
	@echo "🏃 Running service locally..."
	go run cmd/portfolio-service/main.go

clean: ## Clean up Docker resources
	@echo "🧹 Cleaning up..."
	docker system prune -f

.DEFAULT_GOAL := help
