.PHONY: help build run test integration-test lint clean docker-build docker-up docker-down

# Variables
APP_NAME=company-service
BINARY_NAME=main
DOCKER_IMAGE=company-service:latest

help: ## Display this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build the application
	@echo "Building $(APP_NAME)..."
	@go build -o $(BINARY_NAME) ./cmd/server

run: ## Run the application
	@echo "Running $(APP_NAME)..."
	@go run ./cmd/server/main.go

test: ## Run unit tests
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html

integration-test: ## Run integration tests
	@echo "Running integration tests..."
	@go test -v -race -tags=integration ./tests/integration/...

lint: ## Run linter
	@echo "Running linter..."
	@golangci-lint run --timeout 5m

fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...
	@gofmt -s -w .

vet: ## Run go vet
	@echo "Running go vet..."
	@go vet ./...

tidy: ## Tidy dependencies
	@echo "Tidying dependencies..."
	@go mod tidy

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	@go mod download

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -f $(BINARY_NAME)
	@rm -f coverage.out coverage.html

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE) .

docker-up: ## Start all services with docker-compose
	@echo "Starting services..."
	@docker-compose up -d

docker-down: ## Stop all services
	@echo "Stopping services..."
	@docker-compose down

docker-logs: ## Show docker-compose logs
	@docker-compose logs -f

docker-clean: ## Remove all containers, volumes, and images
	@echo "Cleaning Docker resources..."
	@docker-compose down -v
	@docker rmi $(DOCKER_IMAGE) || true

db-migrate-up: ## Run database migrations (requires running database)
	@echo "Running migrations..."
	@go run ./cmd/server/main.go migrate up

db-migrate-down: ## Rollback database migrations
	@echo "Rolling back migrations..."
	@go run ./cmd/server/main.go migrate down

setup: deps ## Setup development environment
	@echo "Setting up development environment..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

dev: docker-up run ## Start dependencies and run the application

all: clean deps fmt vet lint test build ## Run all checks and build
