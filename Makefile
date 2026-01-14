.PHONY: run build test clean help

# Variables
BINARY_NAME=go-financial-api
GO_VERSION=$(shell go version)

help: ## Display this help screen
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-20s %s\n", $$1, $$2}'

run: ## Run the application
	@echo "Starting $(BINARY_NAME)..."
	go run cmd/main.go

build: ## Build the binary
	@echo "Building $(BINARY_NAME)..."
	go build -o bin/$(BINARY_NAME) cmd/main.go
	@echo "✓ Built successfully at bin/$(BINARY_NAME)"

clean: ## Clean build artifacts
	@echo "Cleaning up..."
	rm -rf bin/
	rm -f $(BINARY_NAME)
	@echo "✓ Cleaned"

test: ## Run tests
	@echo "Running tests..."
	go test -v ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy
	@echo "✓ Dependencies updated"

fmt: ## Format code
	@echo "Formatting code..."
	go fmt ./...
	@echo "✓ Code formatted"

lint: ## Run linter (requires golangci-lint)
	@echo "Running linter..."
	golangci-lint run

vet: ## Run go vet
	@echo "Running go vet..."
	go vet ./...

version: ## Display Go version
	@echo "Go version: $(GO_VERSION)"

.DEFAULT_GOAL := help
