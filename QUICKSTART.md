# Quick Reference Guide

## Installation & Setup

### Quick Start (30 seconds)

```bash
cd linkedin-simulator
make init      # Install dependencies & setup directories
make build     # Compile the application
make demo      # Run interactive demo
```

### Manual Setup

```bash
# Install dependencies
go mod download

# Create necessary directories
mkdir -p data/mock-profiles logs reports

# Build application
go build -o linkedin-simulator ./cmd/linkedin-simulator

# Run demo
bash demo.sh
```

## Command Reference

### Login

```bash
./linkedin-simulator login [username] [password]

# Examples
./linkedin-simulator login demo.user@example.com demo_password
./linkedin-simulator login john.doe@email.com password123

# Output: SessionID, Username, ExpiresAt
```

### Search

```bash
./linkedin-simulator search "[keyword]"

# Examples
./linkedin-simulator search "software engineer"
./linkedin-simulator search "golang developer"
./linkedin-simulator search "machine learning"

# Output: Top 5 matching profiles with details
```

### Connect

```bash
./linkedin-simulator connect [profile-id] "[message]"

# Examples
./linkedin-simulator connect 1 "Hi, would love to connect!"
./linkedin-simulator connect 42 "Great profile, let's connect"

# Output: Request sent, simulation of response
```

### Message

```bash
./linkedin-simulator message [profile-id] "[content]"

# Examples
./linkedin-simulator message 1 "Hi John, how are you?"
./linkedin-simulator message 5 "Great meeting you at the conference"

# Output: Message typed with simulation delays
```

### Status

```bash
./linkedin-simulator status

# Output: Current session, statistics, configuration
```

### Demo

```bash
./linkedin-simulator demo

# Runs full workflow:
# 1. Login
# 2. Search for "software engineer"
# 3. Connect to first profile
# 4. Send message
# 5. Display statistics
```

### Info

```bash
./linkedin-simulator info

# Output: Full project documentation and disclaimer
```

### Help

```bash
./linkedin-simulator --help
./linkedin-simulator [command] --help

# Examples
./linkedin-simulator search --help
./linkedin-simulator connect --help
```

## Configuration

### Main Config File: `config/config.yaml`

```yaml
# Application settings
app:
  name: "LinkedIn Simulator"
  version: "1.0.0"

# Logging configuration
logging:
  level: "info" # debug, info, warn, error
  format: "json" # json or text

# Database
database:
  path: "./data/simulator.db"

# Search settings
search:
  max_results: 5

# Connection limits (per day/hour)
connect:
  max_per_day: 50 # 50 connections/day
  max_per_hour: 10 # 10 connections/hour
  cooldown_ms: 1000 # 1 second minimum between requests

# Message settings
message:
  max_per_hour: 20 # 20 messages/hour
  typing_speed_wpm: 60 # Words per minute

# Stealth/Anti-detection
stealth:
  business_hours_start: "09:00"
  business_hours_end: "17:00"
```

### Environment Variables

Override config values with `APP_` prefix:

```bash
export APP_LOG_LEVEL=debug
export APP_DATABASE_PATH=/custom/path/db.sqlite
export APP_CONNECT_MAX_PER_DAY=100
export APP_MESSAGE_TYPING_SPEED_WPM=80
```

Copy `.env.example` to `.env` and edit:

```bash
cp config/.env.example config/.env
```

## Make Commands

```bash
# Building
make build          # Compile application
make dev-build      # Build with debug symbols
make install-deps   # Install Go dependencies

# Running
make run           # Build and run
make demo          # Run demo script
make verbose       # Run with verbose logging

# Testing
make test          # Run all tests
make test-cover    # Run tests with coverage report

# Code Quality
make fmt           # Format code (gofmt)
make lint          # Run linter (golangci-lint)

# Database
make db-reset      # Delete database (fresh start)
make db-backup     # Backup current database

# Cleanup
make clean         # Remove build artifacts
make docs          # Generate documentation

# Info
make version       # Show version info
make quick-start   # Quick start guide
make help          # Show all commands
```

## Docker Commands

### Build Docker Image

```bash
docker build -t linkedin-simulator:latest .
```

### Run with Docker Compose

```bash
docker-compose up              # Start container
docker-compose down            # Stop container
docker-compose logs -f         # View logs
docker-compose exec linkedin-simulator bash  # Shell access
```

### Run Docker Command

```bash
docker run -it linkedin-simulator:latest ./linkedin-simulator --help
docker run -it linkedin-simulator:latest ./linkedin-simulator demo
```

## Testing

### Run Tests

```bash
# All tests
go test ./...

# Specific package
go test ./internal/auth
go test ./internal/stealth

# With verbose output
go test -v ./...

# With coverage
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out  # Open in browser
```

### Run Using Make

```bash
make test          # Basic test run
make test-cover    # Generate coverage.html
```

## Project Structure

```
linkedin-simulator/
├── cmd/
│   └── linkedin-simulator/
│       └── main.go           # CLI entry point
├── internal/
│   ├── auth/                 # Authentication
│   ├── search/               # Profile search
│   ├── connect/              # Connections
│   ├── message/              # Messaging
│   ├── stealth/              # Anti-detection
│   ├── config/               # Configuration
│   ├── storage/              # Database
│   └── logging/              # Logging
├── config/
│   ├── config.yaml           # Main config
│   └── .env.example          # Env template
├── tests/                    # Unit tests
├── data/
│   └── mock-profiles/
│       └── profiles.json     # Sample data
├── go.mod                    # Go module
├── Makefile                  # Build targets
├── Dockerfile                # Docker image
├── docker-compose.yml        # Compose config
├── README.md                 # Full documentation
├── CONTRIBUTING.md           # Contribution guide
├── CHANGELOG.md              # Version history
├── LICENSE                   # MIT License + disclaimer
└── demo.sh                   # Demo script
```

## Common Workflows

### Workflow 1: Basic Demonstration

```bash
make build
./linkedin-simulator login demo.user@example.com demo_password
./linkedin-simulator search "engineer"
./linkedin-simulator status
```

### Workflow 2: Interactive Demo

```bash
make demo
# or
bash demo.sh
```

### Workflow 3: Development

```bash
# Setup
make init

# Make changes
# ... edit files ...

# Build and test
make fmt           # Format code
make lint          # Check quality
make test          # Run tests
make build         # Compile

# Run
./linkedin-simulator demo
```

### Workflow 4: Docker Development

```bash
# Build image
docker build -t linkedin-simulator:dev .

# Run container
docker run -it -v $(pwd):/app linkedin-simulator:dev bash

# Inside container
cd /app
make test
make build
./linkedin-simulator demo
```

## Troubleshooting

### Build Issues

```bash
# Clean and rebuild
make clean
make install-deps
make build
```

### Database Issues

```bash
# Reset database
make db-reset

# Backup before reset
make db-backup
```

### Test Failures

```bash
# Run tests with verbose output
go test -v ./...

# Run specific test
go test -run TestName ./internal/module
```

### Configuration Issues

```bash
# Check config loading
./linkedin-simulator status

# Validate YAML
# Use online YAML validators or
# Check config/config.yaml syntax
```

### Environment Setup

```bash
# Verify Go installation
go version

# Check Make installation
make --version

# Verify dependencies
go mod verify
```

## Performance Tips

1. **Large Searches**: Increase `search.max_results` in config
2. **Rate Limiting**: Adjust daily/hourly limits in config
3. **Database**: Use `:memory:` for in-memory database
4. **Logging**: Set to `warn` for production, `debug` for development

## Key Files to Know

| File                             | Purpose                    |
| -------------------------------- | -------------------------- |
| `config/config.yaml`             | Main configuration         |
| `cmd/linkedin-simulator/main.go` | CLI application            |
| `internal/*/`                    | Core functionality modules |
| `tests/`                         | Unit tests                 |
| `README.md`                      | Full documentation         |
| `Makefile`                       | Build automation           |

## Getting Help

1. **View Help**: `./linkedin-simulator --help`
2. **Check README**: Full documentation
3. **Read CONTRIBUTING.md**: Guidelines and setup
4. **See Examples**: Run `make demo` or `bash demo.sh`
5. **Test Coverage**: Look at `tests/` directory

## Important Reminders

⚠️ **This is an EDUCATIONAL PROJECT ONLY**

- ✅ Use for learning
- ✅ Use for demonstrations
- ✅ Use for understanding concepts
- ❌ Do NOT use with real LinkedIn
- ❌ Do NOT use for unauthorized access
- ❌ Do NOT use for harmful purposes

See LICENSE and README.md for complete terms.

## Quick Checklist

- [ ] Installed Go 1.21+
- [ ] Cloned repository
- [ ] Ran `make init` to setup
- [ ] Ran `make build` to compile
- [ ] Ran `make test` to verify
- [ ] Ran `make demo` to see it work
- [ ] Read README.md for details
- [ ] Read CONTRIBUTING.md for development

## Next Steps

1. Explore the codebase: `ls -la`
2. Run a command: `./linkedin-simulator demo`
3. Check configuration: `cat config/config.yaml`
4. Review code: `cat cmd/linkedin-simulator/main.go`
5. Run tests: `make test`
6. Read documentation: `cat README.md`

Happy exploring! 🚀
