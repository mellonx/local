.PHONY: help test test-unit test-integration run docker-up docker-down tidy fmt lint

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

tidy: ## Download and clean dependencies
	go mod tidy

fmt: ## Format code
	go fmt ./...

test: ## Run all tests
	go test -v -race -coverprofile=coverage.out ./...

test-unit: ## Run unit tests only (no database/Redis required)
	go test -v -race ./internal/service/... ./internal/handler/...

run: ## Run the server locally (requires MySQL and Redis)
	go run ./cmd/server/main.go

docker-up: ## Start MySQL, Redis, and the app via Docker Compose
	docker-compose up --build -d

docker-down: ## Stop and remove Docker containers
	docker-compose down

docker-logs: ## Tail app logs
	docker-compose logs -f app

build: ## Build the binary
	go build -o bin/server ./cmd/server

lint: ## Run golangci-lint (requires golangci-lint installed)
	golangci-lint run
