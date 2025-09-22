# Makefile for QuicSync

.PHONY: help build test clean run-dev stop-dev logs docker-build docker-up docker-down

# Default target
help: ## Show this help message
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

# Build targets
build: ## Build the applications
	@echo "Building QuicSync applications..."
	go build -o bin/quicsync-agent ./cmd/replication-agent
	go build -o bin/quicsync-admin ./cmd/admin-server

build-linux: ## Build for Linux (useful for Docker)
	@echo "Building for Linux..."
	GOOS=linux GOARCH=amd64 go build -o bin/quicsync-agent-linux ./cmd/replication-agent
	GOOS=linux GOARCH=amd64 go build -o bin/quicsync-admin-linux ./cmd/admin-server

# Development targets
run-dev: ## Start development environment with Docker Compose
	@echo "Starting development environment..."
	docker-compose up -d nats postgres-us-east postgres-eu-west postgres-ap-south
	@echo "Waiting for services to be ready..."
	sleep 10
	@echo "Development environment is ready!"
	@echo "NATS: http://localhost:8222"
	@echo "PostgreSQL US-East: localhost:5432"
	@echo "PostgreSQL EU-West: localhost:5433"
	@echo "PostgreSQL AP-South: localhost:5434"

stop-dev: ## Stop development environment
	@echo "Stopping development environment..."
	docker-compose down

logs: ## Show logs from development environment
	docker-compose logs -f

# Docker targets
docker-build: ## Build Docker images
	@echo "Building Docker images..."
	docker build -t quicsync:latest .

docker-up: ## Start full Docker environment
	@echo "Starting full Docker environment..."
	docker-compose up -d

docker-down: ## Stop Docker environment
	@echo "Stopping Docker environment..."
	docker-compose down -v

docker-rebuild: ## Rebuild and restart Docker environment
	@echo "Rebuilding Docker environment..."
	docker-compose down -v
	docker-compose build --no-cache
	docker-compose up -d

# Test targets
test: ## Run tests
	@echo "Running tests..."
	go test -v ./...

test-integration: ## Run integration tests
	@echo "Running integration tests..."
	go test -v -tags=integration ./...

# Database targets
db-migrate: ## Run database migrations
	@echo "Running database migrations..."
	docker-compose exec postgres-us-east psql -U postgres -d testdb -f /docker-entrypoint-initdb.d/01-init.sql
	docker-compose exec postgres-eu-west psql -U postgres -d testdb -f /docker-entrypoint-initdb.d/01-init.sql
	docker-compose exec postgres-ap-south psql -U postgres -d testdb -f /docker-entrypoint-initdb.d/01-init.sql

db-seed: ## Seed databases with test data
	@echo "Seeding databases..."
	./scripts/seed-data.sh

# Code quality targets
fmt: ## Format code
	@echo "Formatting code..."
	go fmt ./...

vet: ## Vet code
	@echo "Vetting code..."
	go vet ./...

lint: ## Run linter (requires golangci-lint)
	@echo "Running linter..."
	golangci-lint run

# Clean targets
clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	go clean -cache
	docker system prune -f

clean-volumes: ## Clean Docker volumes (WARNING: removes all data)
	@echo "Cleaning Docker volumes..."
	docker-compose down -v
	docker volume prune -f

# Demo targets
demo-setup: ## Set up complete demo environment
	@echo "Setting up demo environment..."
	make docker-build
	make docker-up
	sleep 15
	make db-seed
	@echo "Demo environment ready!"
	@echo "Check the logs with: make logs"

demo-test: ## Run a test replication scenario
	@echo "Running replication test..."
	./scripts/test-replication.sh

# Development helpers
deps: ## Install dependencies
	@echo "Installing dependencies..."
	go mod tidy
	go mod download

generate: ## Generate code (if using code generation)
	@echo "Generating code..."
	go generate ./...

# Monitoring targets
monitor: ## Show system status
	@echo "=== NATS Status ==="
	curl -s http://localhost:8222/varz | jq '.connections, .in_msgs, .out_msgs'
	@echo "=== Database Status ==="
	docker-compose ps
	@echo "=== QuicSync Agents ==="
	docker-compose logs --tail=5 quicsync-us-east quicsync-eu-west quicsync-ap-south

# Quick start
quick-start: ## Quick start for new developers
	@echo "🚀 QuicSync Quick Start"
	@echo "1. Installing dependencies..."
	make deps
	@echo "2. Building applications..."
	make build
	@echo "3. Starting development environment..."
	make run-dev
	@echo "4. Setting up demo data..."
	sleep 10 && make db-seed
	@echo "✅ Ready! Run 'make demo-test' to test replication"