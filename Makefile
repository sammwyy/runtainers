# Runtainer Makefile

# Variables
BINARY_NAME=runtainer
CLI_BINARY_NAME=runtainer-cli
BUILD_DIR=bin
GO_FILES=$(shell find . -name "*.go" -type f)

# Default target
.PHONY: all
all: build

# Build server binary
.PHONY: build
build: clean
	@echo "Building Runtainer server..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) cmd/server/main.go
	@echo "✅ Server built successfully: $(BUILD_DIR)/$(BINARY_NAME)"

# Build CLI binary
.PHONY: build-cli
build-cli: clean-cli
	@echo "Building Runtainer CLI..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(CLI_BINARY_NAME) cmd/cli/*.go
	@echo "✅ CLI built successfully: $(BUILD_DIR)/$(CLI_BINARY_NAME)"

# Build both binaries
.PHONY: build-all
build-all: build build-cli

# Run server in development mode
.PHONY: run
run:
	@echo "Starting Runtainer server..."
	RUNTIME_MASTER_TOKEN=dev-master-token \
	PORT=8080 \
	go run cmd/server/main.go

# Run with Docker Compose
.PHONY: docker-up
docker-up:
	@echo "Starting Runtainer with Docker Compose..."
	docker-compose up --build

.PHONY: docker-down
docker-down:
	@echo "Stopping Docker Compose..."
	docker-compose down

# Development helpers
.PHONY: dev
dev:
	@echo "Starting development server with hot reload..."
	air -c .air.toml

# Testing
.PHONY: test
test:
	@echo "Running tests..."
	go test -v ./...

.PHONY: test-coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Linting
.PHONY: lint
lint:
	@echo "Running linter..."
	golangci-lint run

# Format code
.PHONY: fmt
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Tidy dependencies
.PHONY: tidy
tidy:
	@echo "Tidying dependencies..."
	go mod tidy
	go mod vendor

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning server build artifacts..."
	rm -rf $(BUILD_DIR)/$(BINARY_NAME)

.PHONY: clean-cli
clean-cli:
	@echo "Cleaning CLI build artifacts..."
	rm -rf $(BUILD_DIR)/$(CLI_BINARY_NAME)

.PHONY: clean-all
clean-all:
	@echo "Cleaning all build artifacts..."
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

# Install dependencies
.PHONY: deps
deps:
	@echo "Installing dependencies..."
	go mod download
	go install github.com/cosmtrek/air@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Generate mock data for testing
.PHONY: mock-data
mock-data:
	@echo "Generating mock container data..."
	@mkdir -p test-data
	echo '{"env": {"NODE_ENV": "development"}, "ports": [{"host": 3000, "container": 3000}], "volumes": []}' > test-data/node-config.json
	echo '{"env": {"PYTHON_ENV": "development"}, "ports": [{"host": 8000, "container": 8000}], "volumes": []}' > test-data/python-config.json
	@echo "✅ Mock data generated in test-data/"

# CLI usage examples
.PHONY: examples
examples: build-cli
	@echo "Runtainer CLI Examples:"
	@echo ""
	@echo "1. List containers:"
	@echo "   $(BUILD_DIR)/$(CLI_BINARY_NAME) -token=your-master-token -cmd=list"
	@echo ""
	@echo "2. Create Node.js container:"
	@echo "   $(BUILD_DIR)/$(CLI_BINARY_NAME) -token=your-master-token -cmd=create -image=ccw-node:latest"
	@echo ""
	@echo "3. Create with config file:"
	@echo "   $(BUILD_DIR)/$(CLI_BINARY_NAME) -token=your-master-token -cmd=create -image=ccw-python:latest -config=test-data/python-config.json"
	@echo ""
	@echo "4. Start container:"
	@echo "   $(BUILD_DIR)/$(CLI_BINARY_NAME) -token=your-master-token -cmd=start -id=<container-id>"
	@echo ""
	@echo "5. Get container status:"
	@echo "   $(BUILD_DIR)/$(CLI_BINARY_NAME) -token=your-master-token -cmd=status -id=<container-id>"

# Docker image build
.PHONY: docker-build
docker-build:
	@echo "Building Docker image..."
	docker build -t runtainer:latest .

# Production deployment helpers
.PHONY: deploy-staging
deploy-staging: build-all
	@echo "Deploying to staging..."
	# Add your staging deployment commands here

.PHONY: deploy-prod
deploy-prod: build-all test
	@echo "Deploying to production..."
	# Add your production deployment commands here

# Help target
.PHONY: help
help:
	@echo "Runtainer - Container Orchestrator"
	@echo ""
	@echo "Available targets:"
	@echo "  build         - Build server binary"
	@echo "  build-cli     - Build CLI binary"
	@echo "  build-all     - Build both server and CLI"
	@echo "  run           - Run server in development mode"
	@echo "  docker-up     - Start with Docker Compose"
	@echo "  docker-down   - Stop Docker Compose"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage"
	@echo "  lint          - Run linter"
	@echo "  fmt           - Format code"
	@echo "  clean         - Clean build artifacts"
	@echo "  deps          - Install dependencies"
	@echo "  mock-data     - Generate test data"
	@echo "  examples      - Show CLI usage examples"
	@echo "  help          - Show this help"