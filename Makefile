.PHONY: help run build test clean tidy wire install-tools

# Default target
help:
	@echo "Available commands:"
	@echo "  make run          - Run the application"
	@echo "  make build        - Build the application"
	@echo "  make test         - Run tests"
	@echo "  make test-cover   - Run tests with coverage"
	@echo "  make clean        - Clean build artifacts"
	@echo "  make tidy         - Tidy go modules"
	@echo "  make wire         - Generate wire dependency injection code"
	@echo "  make install-tools - Install required tools (wire, etc.)"
	@echo "  make lint         - Run golangci-lint"

# Run the application
run:
	go run ./cmd/api

# Build the application
build:
	go build -o bin/api ./cmd/api

# Run tests
test:
	go test -v ./...

# Run tests with coverage
test-cover:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

# Tidy go modules
tidy:
	go mod tidy
	go mod verify

# Generate wire dependency injection code
wire:
	cd cmd/api && wire

# Install required tools
install-tools:
	go install github.com/google/wire/cmd/wire@latest

# Run golangci-lint (if installed)
lint:
	golangci-lint run --timeout=5m
