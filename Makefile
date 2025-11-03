# Makefile for Receipt Generator

.PHONY: help build run test clean install deps

help: ## Show this help message
	@echo "Receipt Generator - Makefile commands:"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

build: ## Build the server binary
	@echo "🔨 Building receipt-generator..."
	go build -o bin/receipt-generator.exe ./cmd/server

run: ## Run the server (requires build)
	@echo "🚀 Starting server..."
	./bin/receipt-generator.exe

dev: ## Run server with hot reload (requires air)
	@echo "🔥 Starting dev server with air..."
	air

test: ## Run all tests
	@echo "🧪 Running tests..."
	go test -v -cover ./...

test-coverage: ## Run tests with coverage report
	@echo "📊 Generating coverage report..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

install: ## Install dependencies
	@echo "📦 Installing dependencies..."
	go mod download
	go mod tidy

deps: ## Update dependencies
	@echo "🔄 Updating dependencies..."
	go get -u ./...
	go mod tidy

clean: ## Clean build artifacts and generated files
	@echo "🧹 Cleaning..."
	rm -rf bin/
	rm -rf receipts/*.pdf
	rm -rf receipts/.temp_logos/
	rm -f coverage.out coverage.html

lint: ## Run linter
	@echo "🔍 Running linter..."
	golangci-lint run

format: ## Format code
	@echo "✨ Formatting code..."
	go fmt ./...

docker-build: ## Build Docker image
	@echo "🐳 Building Docker image..."
	docker build -t receipt-generator:latest .

docker-run: ## Run Docker container
	@echo "🐳 Running Docker container..."
	docker run -p 8080:8080 -e API_KEY=your-secret-key receipt-generator:latest

.DEFAULT_GOAL := help
