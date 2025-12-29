.PHONY: help build run test clean install-deps demo fmt lint docs

# Default target
help:
	@echo "LinkedIn Simulator - Available Commands"
	@echo "========================================"
	@echo "make build       - Build the application"
	@echo "make run         - Build and run the application"
	@echo "make demo        - Run demo workflow"
	@echo "make test        - Run unit tests"
	@echo "make test-cover  - Run tests with coverage"
	@echo "make clean       - Clean build artifacts"
	@echo "make install-deps - Install Go dependencies"
	@echo "make fmt         - Format code"
	@echo "make lint        - Run linter"
	@echo "make docs        - Generate documentation"

# Build the application
build:
	@echo "Building linkedin-simulator..."
	@go build -o linkedin-simulator ./cmd/linkedin-simulator
	@echo "✅ Build complete! Run with: ./linkedin-simulator"

# Run the application
run: build
	./linkedin-simulator

# Run demo
demo: build
	@bash demo.sh

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Run tests with coverage
test-cover:
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "✅ Coverage report generated: coverage.html"

# Install dependencies
install-deps:
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy
	@echo "✅ Dependencies installed"

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...
	@echo "✅ Code formatted"

# Run linter
lint:
	@echo "Running linter..."
	@which golangci-lint > /dev/null || go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@golangci-lint run ./... --deadline=5m
	@echo "✅ Linter complete"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -f linkedin-simulator
	@rm -f coverage.out coverage.html
	@rm -rf dist/
	@echo "✅ Clean complete"

# Generate documentation
docs:
	@echo "Generating documentation..."
	@go doc -all ./internal/... > docs.txt
	@echo "✅ Documentation generated: docs.txt"

# Initialize development environment
init: install-deps
	@echo "Setting up environment..."
	@mkdir -p data/mock-profiles
	@mkdir -p reports
	@mkdir -p logs
	@cp config/.env.example config/.env
	@echo "✅ Development environment ready"

# Development build (with debug info)
dev-build:
	@echo "Building with debug info..."
	@go build -gcflags="all=-N -l" -o linkedin-simulator ./cmd/linkedin-simulator
	@echo "✅ Debug build complete"

# Run with verbose logging
verbose:
	@./linkedin-simulator --config config/config.yaml || make build && ./linkedin-simulator

# Check dependencies for vulnerabilities
vuln-check:
	@echo "Checking for vulnerabilities..."
	@go list -json -m all | go-vulncheck stdin || echo "⚠️  Install go-vulncheck: go install golang.org/x/vuln/cmd/govulncheck@latest"

# Print version info
version:
	@echo "LinkedIn Simulator - Version Information"
	@grep "Version" config/config.yaml
	@go version

# Database operations
db-reset:
	@echo "Resetting database..."
	@rm -f data/simulator.db data/simulator.db-shm data/simulator.db-wal
	@echo "✅ Database reset"

db-backup:
	@echo "Backing up database..."
	@mkdir -p backups
	@cp data/simulator.db backups/simulator-$(shell date +%Y%m%d-%H%M%S).db
	@echo "✅ Database backed up"

# Help targets
quick-start:
	@echo "🚀 Quick Start"
	@echo "=============="
	@echo "1. Install dependencies: make init"
	@echo "2. Build application: make build"
	@echo "3. Run demo: make demo"
	@echo "4. View help: ./linkedin-simulator --help"

# All-in-one setup
all: clean init build test
	@echo "✅ Everything ready!"
