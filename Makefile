.PHONY: help build run test clean stop restart docker-build docker-run docker-down docker-logs check-config kill-server format test-coverage test-verbose test-race test-bench test-package check-coverage test-deps

# Default target
help: Show this help message
	@echo "llmock - LLM Mock Service for Testing & Development"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Available targets:"
	@echo "  make run              - Run the server locally"
	@echo "  make build            - Build the Go binary"
	@echo "  make test             - Run all tests"
	@echo "  make test-verbose     - Run tests with verbose output"
	@echo "  make test-coverage    - Run tests with coverage report"
	@echo "  make test-race        - Run tests with race detector"
	@echo "  make test-bench       - Run benchmarks"
	@echo "  make test-package     - Run tests for specific package"
	@echo "  make check-coverage   - Verify 90%+ coverage threshold"
	@echo "  make test-deps        - Install test dependencies"
	@echo "  make clean            - Clean build artifacts and test files"
	@echo "  make stop             - Stop the running server"
	@echo "  make restart          - Restart the server"
	@echo "  make docker-build     - Build Docker image"
	@echo "  make docker-run       - Run Docker container"
	@echo "  make docker-down      - Stop Docker containers"
	@echo "  make docker-logs      - Show Docker logs"
	@echo "  make check-config     - Validate config file syntax"
	@echo "  make format           - Format Go code"
	@echo "  make deps             - Install dependencies"

# Development targets
run: build
	@echo "Starting llmock server..."
	@go run cmd/server/main.go

build:
	@echo "Building llmock..."
	@go build -o llmock cmd/server/main.go
	@echo "Build complete: ./llmock"

# Test parameters
TEST_TIMEOUT=10s
COVERAGE_FILE=coverage.out
COVERAGE_HTML=coverage.html

test:
	@echo "Running tests..."
	@go test -timeout=$(TEST_TIMEOUT) ./...
	@echo "✓ All tests passed"

test-verbose:
	@echo "Running tests (verbose)..."
	@go test -timeout=$(TEST_TIMEOUT) -v ./...

test-coverage:
	@echo "Running tests with coverage..."
	@go test -timeout=$(TEST_TIMEOUT) -coverprofile=$(COVERAGE_FILE) -covermode=atomic ./...
	@echo ""
	@echo "Coverage Summary:"
	@go tool cover -func=$(COVERAGE_FILE) | tail -1
	@echo ""
	@echo "Generating HTML coverage report: $(COVERAGE_HTML)"
	@go tool cover -html=$(COVERAGE_FILE) -o=$(COVERAGE_HTML)
	@echo "✓ Coverage report generated: open $(COVERAGE_HTML)"

test-verbose-coverage: test-coverage
	@echo ""
	@echo "Detailed coverage by file:"
	@go tool cover -func=$(COVERAGE_FILE)

test-race:
	@echo "Running tests with race detector..."
	@go test -timeout=$(TEST_TIMEOUT) -race ./...

test-bench:
	@echo "Running benchmarks..."
	@go test -timeout=$(TEST_TIMEOUT) -bench=. -benchmem ./...

test-package:
	@if [ -z "$(PKG)" ]; then \
		echo "Usage: make test-package PKG=./internal/config"; \
		exit 1; \
	fi
	@echo "Testing package: $(PKG)"
	@go test -timeout=$(TEST_TIMEOUT) -v $(PKG)

check-coverage: test-coverage
	@echo "Checking coverage threshold (90%)..."
	@coverage=$$(go tool cover -func=$(COVERAGE_FILE) | tail -1 | awk '{print $$3}' | sed 's/%//'); \
	if [ $$(echo "$$coverage < 90.0" | bc -l) -eq 1 ]; then \
		echo "✗ Coverage $$coverage% is below 90% threshold"; \
		exit 1; \
	else \
		echo "✓ Coverage $$coverage% meets 90% threshold"; \
	fi

test-deps:
	@echo "Installing test dependencies..."
	@go get github.com/stretchr/testify/assert
	@go get github.com/stretchr/testify/require
	@go get github.com/stretchr/testify/suite
	@go get github.com/stretchr/testify/mock
	@echo "✓ Test dependencies installed"

clean:
	@echo "Cleaning..."
	@go clean -cache
	@rm -f llmock
	@rm -f $(COVERAGE_FILE) $(COVERAGE_HTML)
	@echo "Clean complete"

stop:
	@echo "Stopping llmock server..."
	@pkill -9 llmock || echo "No server running"

restart: stop run
	@echo "Restarting llmock server..."

# Docker targets
docker-build:
	@echo "Building Docker image..."
	@docker build -t llmock:latest .

docker-run: docker-build
	@echo "Running Docker container..."
	@docker run --rm -p 8081:8080 -v $(PWD)/configs:/app/configs:ro llmock:latest

docker-down:
	@echo "Stopping Docker containers..."
	@docker-compose down 2>/dev/null || echo "No containers running"

docker-logs:
	@echo "Showing Docker logs..."
	@docker-compose logs -f

# Utility targets
check-config:
	@echo "Checking config file syntax..."
	@if command -v yamllint >/dev/null 2>&1; then \
		yamllint configs/config.yaml; \
	else \
		echo "yamllint not installed, basic check..."; \
		cat configs/config.yaml; \
	fi

format:
	@echo "Formatting Go code..."
	@go fmt ./...

deps:
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy

kill-server:
	@echo "Killing any llmock processes..."
	@pkill -9 llmock || echo "No processes found"

# Development workflow
dev: deps format run

# CI/CD targets
ci: format test build

# All targets
all: deps format build
