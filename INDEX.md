# 📚 Project Index & File Guide

## 📂 Complete File Structure

```
linkedin-simulator/ (Project Root)
│
├── 📄 Documentation (6 files)
│   ├── README.md                      # 650+ lines - Main documentation
│   ├── QUICKSTART.md                  # Quick reference guide
│   ├── PROJECT_SUMMARY.md             # Complete project overview
│   ├── CONTRIBUTING.md                # Contribution guidelines
│   ├── CHANGELOG.md                   # Version history
│   └── LICENSE                        # MIT License + legal disclaimer
│
├── ⚙️ Configuration (3 files)
│   ├── go.mod                         # Go module definition
│   ├── config/config.yaml             # Main configuration (110 lines)
│   └── config/.env.example            # Environment variables template
│
├── 💻 Application (1 file)
│   └── cmd/linkedin-simulator/main.go # CLI app with 7 commands (430 lines)
│
├── 📦 Core Modules (8 files - internal/)
│   ├── internal/logging/logger.go     # Structured logging setup
│   ├── internal/config/config.go      # Configuration loader
│   ├── internal/storage/database.go   # SQLite/GORM persistence
│   ├── internal/auth/authenticator.go # Authentication & sessions
│   ├── internal/search/searcher.go    # Profile search functionality
│   ├── internal/connect/connector.go  # Connection requests
│   ├── internal/message/messenger.go  # Messaging system
│   └── internal/stealth/stealth.go    # Behavior simulation
│
├── 🧪 Tests (2 files)
│   ├── tests/auth_test.go             # Authentication tests
│   └── tests/stealth_test.go          # Stealth module tests
│
├── 📊 Data (1 file)
│   └── data/mock-profiles/profiles.json # Sample profile data
│
├── 🐳 Docker & Build (4 files)
│   ├── Dockerfile                     # Multi-stage Docker build
│   ├── docker-compose.yml             # Docker Compose configuration
│   ├── Makefile                       # Build automation (15+ targets)
│   ├── .gitignore                     # Git exclusions
│   └── demo.sh                        # Interactive demo script
│
└── 📋 This File
    └── INDEX.md                       # You are here!
```

## 📋 File Descriptions

### Documentation Files

#### README.md (650+ lines)

**Purpose**: Complete project documentation  
**Contains**:

- ⚠️ Prominent disclaimer
- 🎯 Features overview (7 modules)
- 🏗️ Architecture and structure
- 📦 Installation guide
- 💡 7 detailed usage examples
- ⚙️ Configuration reference
- 🔧 Module deep-dives (code examples)
- 📐 Mathematical models explained
- 🗄️ Database schema (SQL)
- ⏱️ Rate limiting details
- 📊 Performance characteristics
- ✅ Ethics guidelines
- 🤝 Contributing information

**When to Use**: Start here for comprehensive project understanding

#### QUICKSTART.md

**Purpose**: Quick reference guide  
**Contains**:

- 🚀 30-second setup
- 📝 Command reference (all 7 commands)
- ⚙️ Configuration guide
- 💾 Environment variables
- 📚 Make targets explained
- 🐳 Docker usage
- 🧪 Testing commands
- 🔧 Troubleshooting
- ✅ Quick checklist

**When to Use**: Quick lookup for commands and setup

#### PROJECT_SUMMARY.md

**Purpose**: Executive project overview  
**Contains**:

- 🎯 Goals and objectives
- ✅ Deliverables checklist
- 🏗️ Architecture overview
- 📊 Feature matrix
- 📈 Code statistics
- 🧪 Testing summary
- 🚀 Getting started
- ⚖️ Ethics compliance
- 📋 Success metrics

**When to Use**: High-level project overview

#### CONTRIBUTING.md (400+ lines)

**Purpose**: Development and contribution guidelines  
**Contains**:

- 📋 Code of conduct
- 🛠️ Development setup
- 📝 Code standards & style guide
- ✅ Testing requirements
- 💬 Commit guidelines
- 🔄 Pull request process
- 💡 Contribution ideas (easy/medium/advanced)
- 👀 Review process
- 📚 Resources & references

**When to Use**: Before contributing code changes

#### CHANGELOG.md (300+ lines)

**Purpose**: Version history and roadmap  
**Contains**:

- ✅ v1.0.0 release features
- 🎯 Planned features
- 🐛 Known issues
- 📈 Performance characteristics
- 🔮 Future enhancements
- 📝 Contribution guidelines for changelog

**When to Use**: Check what's changed, what's planned

#### LICENSE

**Purpose**: Legal terms and disclaimers  
**Contains**:

- 📜 MIT License terms
- ⚠️ Legal disclaimer
- ❌ Prohibited uses
- ✅ Acceptable uses
- ⚖️ Liability disclaimer
- 📋 User responsibility statement

**When to Use**: Before using in production or commercial context

### Configuration Files

#### go.mod

**Purpose**: Go module definition  
**Contains**:

- Module name: `github.com/educational/linkedin-simulator`
- 5 direct dependencies (cobra, viper, zap, gorm, sqlite)
- 15+ transitive dependencies

**Lines**: 28 lines  
**When to Use**: `go mod download`, `go mod tidy`

#### config/config.yaml

**Purpose**: Main application configuration  
**Contains** (~50 settings):

- App settings (name, version, mode)
- Logging configuration (level, format, output)
- Database configuration (driver, path)
- Authentication settings (credentials, timeout)
- Search settings (keywords, result limits)
- Connection limits (50/day, 10/hour)
- Message configuration (templates, typing speed)
- Stealth settings (business hours, user agents)
- Action limits and cooldowns
- Reporting configuration

**Lines**: 110 lines  
**When to Use**: Customize application behavior

#### config/.env.example

**Purpose**: Environment variables reference  
**Contains**:

- All ~50 environment variable names
- Default values
- Descriptions and examples

**Lines**: 40 lines  
**When to Use**: Create `.env` file for environment overrides

### Application Files

#### cmd/linkedin-simulator/main.go

**Purpose**: CLI entry point and commands  
**Contains**:

- 7 commands:
  1. `login` - Create mock session
  2. `search` - Find profiles
  3. `connect` - Send connection request
  4. `message` - Send message with typing
  5. `status` - Show statistics
  6. `demo` - Full workflow
  7. `info` - Project information
- Module initialization
- Error handling and logging
- User-friendly output formatting

**Lines**: 430 lines  
**Key Features**: Complete CLI with 7 working commands

### Core Module Files

All located in `internal/` directory (8 modules):

#### internal/logging/logger.go

**Purpose**: Structured logging system  
**Provides**:

- Global logger singleton
- JSON/text format support
- 4 log levels: Debug, Info, Warn, Error
- Color-coded console output
- File rotation support

**Lines**: 62 lines  
**Exports**: `InitLogger()`, `Debug()`, `Info()`, `Warn()`, `Error()`, `Fatal()`

#### internal/config/config.go

**Purpose**: Configuration loading and management  
**Provides**:

- Type-safe config structures
- YAML file loading
- Environment variable override
- Default value management
- Data directory creation

**Lines**: 180 lines  
**Key Function**: `Load(configPath)`

#### internal/storage/database.go

**Purpose**: SQLite persistence layer  
**Provides**:

- 5 GORM models: Profile, Connection, Message, ActionLog, RateLimit
- Full CRUD operations
- Auto-migration
- Rate limit tracking
- Transactional support

**Lines**: 210 lines  
**Models**: 5 database models with 50+ fields

#### internal/auth/authenticator.go

**Purpose**: Session management and authentication  
**Provides**:

- Mock session creation
- Session validation
- Session refresh
- Credential verification
- Session state tracking

**Lines**: 155 lines  
**Features**: Session lifecycle management

#### internal/search/searcher.go

**Purpose**: Profile search functionality  
**Provides**:

- 100+ mock profiles
- Keyword-based search
- Relevance scoring
- Random profile retrieval
- Realistic profile generation

**Lines**: 195 lines  
**Data**: 100+ profiles from 7 companies, 5 roles, 6 locations

#### internal/connect/connector.go

**Purpose**: Connection request management  
**Provides**:

- Connection request sending
- Dual-level rate limiting:
  - Daily: 50/day
  - Hourly: 10/hour
  - Cooldown: 1-5 seconds
- Async response simulation
- Connection state tracking

**Lines**: 190 lines  
**Rate Limits**: Daily (50), Hourly (10), Cooldown (1-5s)

#### internal/message/messenger.go

**Purpose**: Messaging system with typing simulation  
**Provides**:

- Message templates
- Typing simulation (WPM-based)
- Typo probability (5%)
- Message delays (3-8s)
- Hourly rate limiting (20/hour)
- Personalized messages

**Lines**: 200 lines  
**Typing Speed**: 50-150ms per character

#### internal/stealth/stealth.go

**Purpose**: Human behavior simulation  
**Provides**:

- Bezier curve mouse movement (20 points)
- Typing rhythm simulation
- Business hours checking
- Random pauses (100-500ms)
- Jitter calculation (±10%)
- User agent rotation (5 agents)
- Distance calculations
- Activity pattern generation

**Lines**: 310 lines  
**Features**: 9 major stealth techniques

### Test Files

#### tests/auth_test.go

**Purpose**: Authentication module tests  
**Contains**:

- `TestLogin` - Valid login test
- `TestLoginInvalidCredentials` - Error handling
- `TestSessionRefresh` - Session lifecycle

**Lines**: 85 lines  
**Test Count**: 3 test functions

#### tests/stealth_test.go

**Purpose**: Stealth module tests  
**Contains**:

- `TestMouseMovementBezier` - Curve generation
- `TestMousePathLength` - Path validation
- `TestBusinessHours` - Time window checking
- `TestRandomPause` - Timing validation
- `TestJitterCalculation` - Variance checking
- `TestGetRandomUserAgent` - Agent selection
- `TestSimulateActivityPattern` - Pattern validation
- `TestDistanceBetweenPoints` - Math validation

**Lines**: 210 lines  
**Test Count**: 8 test functions

### Data Files

#### data/mock-profiles/profiles.json

**Purpose**: Sample profile data for testing  
**Contains**:

- 10 complete profiles
- Realistic names, companies, locations
- All required fields (ID, names, headline, location, industry, company, timestamps)

**Profiles**: Alice Johnson (Google), Bob Smith (Microsoft), Carol Williams (Amazon), etc.

### Build & Deployment Files

#### Dockerfile

**Purpose**: Docker image creation  
**Features**:

- Multi-stage build (builder + runtime)
- Alpine Linux base (minimal size)
- Go 1.21 builder
- SQLite support
- Health checks
- 80MB+ final image

**Stages**: 2 (builder, runtime)

#### docker-compose.yml

**Purpose**: Docker Compose configuration  
**Features**:

- Volume persistence (data, logs, reports)
- Environment variables
- Resource limits (1 CPU, 512MB RAM)
- Health checks
- Logging configuration
- Network setup

**Services**: 1 (linkedin-simulator)

#### Makefile

**Purpose**: Build automation  
**Targets** (15+):

- Build targets: `build`, `dev-build`, `install-deps`
- Run targets: `run`, `demo`, `verbose`
- Test targets: `test`, `test-cover`
- Code quality: `fmt`, `lint`, `vuln-check`
- Database: `db-reset`, `db-backup`
- Documentation: `docs`
- Utilities: `clean`, `help`, `version`, `init`

**Usage**: `make [target]`

#### .gitignore

**Purpose**: Git exclusion patterns  
**Excludes**:

- Binary files (linkedin-simulator, \*.exe)
- Build artifacts (dist/, vendor/)
- Test output (coverage.\*)
- IDE files (.vscode/, \*.iml)
- Environment files (.env)
- Database files (_.db, _.db-shm, \*.db-wal)
- Log files (logs/_, _.log)
- Report files (reports/\*)
- OS files (.DS_Store, Thumbs.db)

#### demo.sh

**Purpose**: Interactive demonstration script  
**Features**:

- 6 demonstration steps
- Colored output (RED, GREEN, YELLOW, BLUE)
- Automatic build if needed
- User-friendly pauses between steps
- Shows all major commands

**Steps**:

1. Project info
2. Login demo
3. Search demo
4. Status display
5. Full workflow demo
6. Help information

## 🎯 Quick Navigation

### "I want to..."

#### Start Using the Project

→ Read: **QUICKSTART.md** (5 min)  
→ Run: `make init && make build && make demo`

#### Understand the Architecture

→ Read: **README.md** - Architecture section (10 min)  
→ Read: **PROJECT_SUMMARY.md** - Architecture section (5 min)

#### Learn How It Works

→ Read: **README.md** - Features section (15 min)  
→ Review: Individual module files in `internal/`

#### Run Specific Commands

→ Check: **QUICKSTART.md** - Command Reference  
→ Or: `./linkedin-simulator --help`

#### Modify Configuration

→ Edit: `config/config.yaml`  
→ Or: Set environment variables (APP\_ prefix)  
→ Reference: **QUICKSTART.md** - Configuration section

#### Contribute Code

→ Read: **CONTRIBUTING.md** (20 min)  
→ Follow: Code standards section

#### Use with Docker

→ Read: **QUICKSTART.md** - Docker Commands  
→ Or: `docker-compose up`

#### Check What's Included

→ Read: **PROJECT_SUMMARY.md** - Deliverables (5 min)  
→ Or: This file (INDEX.md)

#### Find Example Code

→ Read: **README.md** - Usage Examples (7 sections)  
→ Or: Review `cmd/linkedin-simulator/main.go`

#### Understand the Legal Situation

→ Read: **LICENSE** file  
→ Read: **README.md** - Ethics section  
→ Read: **CONTRIBUTING.md** - Code of Conduct

## 📊 File Statistics

| Category      | Count   | Lines      | Status          |
| ------------- | ------- | ---------- | --------------- |
| Documentation | 6       | 2,000+     | ✅ Complete     |
| Configuration | 3       | 150        | ✅ Complete     |
| Application   | 1       | 430        | ✅ Complete     |
| Modules       | 8       | 1,500+     | ✅ Complete     |
| Tests         | 2       | 295        | ✅ Complete     |
| Data          | 1       | 500+       | ✅ Complete     |
| Build/Deploy  | 4       | 200        | ✅ Complete     |
| **TOTAL**     | **25+** | **4,500+** | **✅ Complete** |

## 🚀 Getting Started

### Option 1: Read-First (Recommended for Learning)

1. Read **QUICKSTART.md** (5 min)
2. Read **README.md** - Features section (10 min)
3. Run `make demo` to see it work
4. Review code in `internal/` directory

### Option 2: Try-First (Recommended for Hands-On)

1. Run `make init`
2. Run `make build`
3. Run `make demo`
4. Try: `./linkedin-simulator search "engineer"`
5. Then read documentation to understand

### Option 3: Deep-Dive (Recommended for Contributors)

1. Read **CONTRIBUTING.md**
2. Read **README.md** - Architecture section
3. Review project structure
4. Set up development environment
5. Explore code files in `internal/`

## ✅ Pre-Flight Checklist

Before using this project, ensure:

- ✅ Go 1.21+ installed (`go version`)
- ✅ Git installed (for cloning)
- ✅ Make installed (for build automation)
- ✅ 100MB free disk space (database, logs)
- ✅ Read LICENSE file
- ✅ Understand educational-use-only policy

## 📝 Notes

### File Organization Philosophy

- **Config files**: In `config/` directory
- **Application code**: In `cmd/` directory
- **Library code**: In `internal/` (private to module)
- **Tests**: In `tests/` directory (can also be `*_test.go` files)
- **Data**: In `data/` directory
- **Documentation**: In project root as `.md` files

### Naming Conventions

- Go files: `lowercase_with_underscores.go`
- Packages: lowercase, single word
- Functions: `CamelCase` (exported) or `camelCase` (private)
- Variables: `camelCase` (single word preferred)
- Constants: `UPPER_CASE` (or `CamelCase` for exported)

### Build Artifacts Location

- Binary: `./linkedin-simulator` (root directory)
- Database: `./data/simulator.db`
- Logs: `./logs/` (if configured)
- Reports: `./reports/` (if configured)

## 🔗 Related Files & Cross-References

### To Understand Features

→ README.md (Features section)  
→ /internal/\* (Implementation)  
→ tests/ (Examples)

### To Set Up

→ QUICKSTART.md (30-sec setup)  
→ Makefile (Build targets)  
→ config/ (Configuration files)

### To Develop

→ CONTRIBUTING.md (Guidelines)  
→ cmd/linkedin-simulator/main.go (CLI structure)  
→ internal/ (Module implementations)

### To Deploy

→ Dockerfile (Container image)  
→ docker-compose.yml (Container orchestration)  
→ Makefile (Build automation)

## 🎓 Learning Resources

### For Go Beginners

- Review `cmd/linkedin-simulator/main.go` for CLI patterns
- Study `internal/` packages for organization
- Check tests for testing patterns

### For Architecture Study

- Read **README.md** - Architecture section
- Review module structure in `internal/`
- Study how modules interact (main.go initialization)

### For Anti-Bot Techniques

- Read `internal/stealth/stealth.go` (Bezier curves, typing, etc.)
- Review **README.md** - Mathematical Models section
- Check tests in `tests/stealth_test.go`

## 📞 Support & Help

**Where to Find Answers:**

| Question                 | Resource                                       |
| ------------------------ | ---------------------------------------------- |
| How do I install?        | QUICKSTART.md or README.md                     |
| What are the commands?   | QUICKSTART.md or `./linkedin-simulator --help` |
| How do I configure?      | QUICKSTART.md or config/config.yaml            |
| What's the architecture? | README.md or PROJECT_SUMMARY.md                |
| How do I develop?        | CONTRIBUTING.md                                |
| What's the license?      | LICENSE file                                   |
| What about ethics?       | README.md - Ethics section or LICENSE          |
| Where's the code?        | This file (INDEX.md) or file tree above        |
| How do I test?           | QUICKSTART.md or Makefile                      |
| How do I deploy?         | QUICKSTART.md - Docker section                 |

---

**Project Status**: ✅ **COMPLETE**  
**Version**: 1.0.0  
**Last Updated**: January 2024  
**Total Files**: 25+  
**Total Lines of Code/Docs**: 4,500+

**Start Here**: **QUICKSTART.md** or **README.md**
