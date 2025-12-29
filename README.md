# LinkedIn Automation Simulator - Educational POC

**⚠️ EDUCATIONAL PURPOSE ONLY - NOT FOR REAL USE ⚠️**

A comprehensive Go-based demonstration tool that simulates LinkedIn automation concepts **without interacting with real LinkedIn services**. This project is designed to teach browser automation, API simulation, and anti-bot evasion techniques in a controlled, educational environment.

## Disclaimer

This project is **strictly for educational purposes**. It does NOT:

- Connect to real LinkedIn services
- Interact with real user accounts
- Violate Terms of Service of any platform
- Enable spam or harassment
- Attempt to circumvent actual security systems

This tool simulates these behaviors **locally** using mock data and mathematical models. Misuse of similar techniques on real services may be illegal and unethical.

## Features

### 1. **Mock Authentication** (`/internal/auth`)

- Simulates LinkedIn login sessions
- Generates mock session tokens
- Manages session expiration and refresh
- Returns mock HTML login pages

### 2. **Profile Search** (`/internal/search`)

- Searches mock profile database
- Generates realistic test data (100+ profiles)
- Ranks results by relevance scores
- Loads profiles from JSON files

### 3. **Connection Management** (`/internal/connect`)

- Simulates connection request sending
- Implements daily limits (50/day)
- Implements hourly rate limiting (10/hour)
- Simulates connection acceptance/rejection
- Random delays between actions

### 4. **Message System** (`/internal/message`)

- Message templates with variable substitution
- Simulates typing time based on content length
- Incorporates typo probability and corrections
- Configurable message delays
- Personalized message generation

### 5. **Stealth & Human Behavior** (`/internal/stealth`)

- **Bezier curve mouse movement**: Mathematical simulation of natural mouse paths
- **Typing rhythm**: Simulates realistic typing with pauses and corrections
- **Random pauses**: Human-like thinking delays
- **Scrolling patterns**: Simulates natural scrolling behavior
- **Business hours**: Activity limited to business hours
- **User agent rotation**: Random browser identification
- **Jitter calculation**: Adds natural variation to movements

### 6. **Data Persistence** (`/internal/storage`)

- SQLite database for local data storage
- Tracks profiles, connections, messages
- Records action logs
- Implements rate limiting counters
- Auto-migration on startup

### 7. **Configuration** (`/internal/config`)

- YAML-based configuration
- Environment variable overrides
- Comprehensive logging setup
- Database settings
- Action limits and delays

## Project Structure

```
linkedin-simulator/
├── cmd/
│   └── linkedin-simulator/
│       └── main.go              # CLI application
├── internal/
│   ├── auth/
│   │   └── authenticator.go     # Mock login/session
│   ├── config/
│   │   └── config.go            # Configuration loader
│   ├── connect/
│   │   └── connector.go         # Connection requests
│   ├── logging/
│   │   └── logger.go            # Structured logging
│   ├── message/
│   │   └── messenger.go         # Message templates
│   ├── search/
│   │   └── searcher.go          # Profile search
│   ├── stealth/
│   │   └── stealth.go           # Human behavior sim
│   └── storage/
│       └── database.go          # SQLite persistence
├── config/
│   ├── config.yaml              # Main configuration
│   └── .env.example             # Environment variables
├── data/
│   └── mock-profiles/           # Test data
├── tests/
│   └── *.go                     # Unit tests
├── go.mod                       # Go module
└── README.md                    # This file
```

## Installation

### Prerequisites

- Go 1.21 or later
- SQLite3 (bundled with Go driver)

### Setup

1. **Clone/Download the project**

```bash
cd linkedin-simulator
```

2. **Install dependencies**

```bash
go mod download
go mod tidy
```

3. **Configure the application**

```bash
cp config/.env.example config/.env
# Edit config/config.yaml as needed
```

4. **Build the application**

```bash
go build -o linkedin-simulator ./cmd/linkedin-simulator
```

## Usage

### Run the application

```bash
./linkedin-simulator [command] [flags]
```

### Available Commands

#### 1. Login

Simulate a LinkedIn login session:

```bash
./linkedin-simulator login [username] [password]
```

Example:

```bash
./linkedin-simulator login demo.user@example.com demo_password
```

#### 2. Search

Search for mock profiles:

```bash
./linkedin-simulator search [keyword]
```

Example:

```bash
./linkedin-simulator search "software engineer"
```

#### 3. Connect

Send a mock connection request:

```bash
./linkedin-simulator connect [profile-id] [optional-message]
```

Example:

```bash
./linkedin-simulator connect 1 "Hi, let's connect!"
```

#### 4. Message

Send a mock message:

```bash
./linkedin-simulator message [profile-id] [content]
```

Example:

```bash
./linkedin-simulator message 1 "Great to connect with you!"
```

#### 5. Status

Show current status and statistics:

```bash
./linkedin-simulator status
```

#### 6. Demo

Run a complete demo workflow:

```bash
./linkedin-simulator demo
```

#### 7. Info

Show project information:

```bash
./linkedin-simulator info
```

## Configuration

### config.yaml

The main configuration file controls:

```yaml
app:
  name: "LinkedIn Automation Simulator"
  mode: "development"

logging:
  level: "info" # debug, info, warn, error
  format: "json"

database:
  driver: "sqlite"
  path: "./data/simulator.db"

connect:
  max_connections_per_day: 50
  max_connection_requests_per_hour: 10
  cooldown_min_ms: 1000
  cooldown_max_ms: 5000

message:
  typing_speed_wpm: 60
  typo_chance_percent: 5
  message_delay_min_ms: 3000
  message_delay_max_ms: 8000

stealth:
  mouse_enabled: true
  business_hours_enabled: true
  business_hours_start: "09:00"
  business_hours_end: "17:00"
```

### Environment Variables

All config values can be overridden with environment variables:

```bash
export LOG_LEVEL=debug
export CONNECT_MAX_PER_DAY=100
./linkedin-simulator search "engineer"
```

## Module Details

### 1. Authentication (`auth/authenticator.go`)

**Purpose**: Simulate LinkedIn login without real credentials

**Key Functions**:

- `Login(username, password)` - Creates mock session
- `IsSessionValid()` - Checks session status
- `RefreshSession()` - Extends session timeout
- `Logout()` - Destroys session

**Example**:

```go
auth := auth.NewAuthenticator(config)
session, err := auth.Login("user@example.com", "password")
```

### 2. Search (`search/searcher.go`)

**Purpose**: Search mock profile database with relevance ranking

**Key Functions**:

- `Search(query, limit)` - Full-text search
- `GetRandomProfiles(count)` - Get random profiles
- `LoadMockProfiles(file)` - Load from JSON

**Example**:

```go
searcher := search.NewSearcher(config, db)
results, err := searcher.Search("software engineer", 10)
```

### 3. Connect (`connect/connector.go`)

**Purpose**: Manage connection requests with rate limiting

**Key Functions**:

- `SendConnectionRequest(profileID, message)` - Send request
- `GetPendingConnections(limit)` - List pending
- `CanSendMoreRequests()` - Check daily limit
- `WaitBetweenActions()` - Apply cooldown

**Rate Limiting Logic**:

- Daily limit: 50 connections/day
- Hourly limit: 10 connections/hour
- Cooldown: 1-5 seconds between actions

**Example**:

```go
connector := connect.NewConnector(config, db)
err := connector.SendConnectionRequest(1, "Hi, let's connect!")
connector.WaitBetweenActions()
```

### 4. Message (`message/messenger.go`)

**Purpose**: Send messages with human-like behavior

**Key Functions**:

- `SendMessage(profileID, content)` - Send message
- `SendTemplateMessage(profileID, template, vars)` - Use template
- `SimulateTyping(content)` - Typing delay
- `GeneratePersonalizedMessage(...)` - Create message

**Typing Simulation**:

- Base speed: Configurable WPM
- Typo chance: 5% probability
- Correction delay: 500-1500ms
- Random pauses every 5-10 characters

**Example**:

```go
messenger := message.NewMessenger(config, db)
err := messenger.SendMessage(1, "Hey there!")
// Includes automatic typing simulation
```

### 5. Stealth (`stealth/stealth.go`)

**Purpose**: Simulate human-like behavior to avoid bot detection

**Key Components**:

#### Bezier Curve Mouse Movement

Generates natural-looking mouse paths using quadratic Bezier curves:

```
P(t) = (1-t)² × P0 + 2(1-t)t × P1 + t² × P2
```

**Features**:

- Control point with random jitter
- 20-point interpolation
- Natural acceleration/deceleration

#### Typing Rhythm

- Variable character duration (50-150ms)
- Random thinking pauses
- Typo and correction simulation

#### Scroll Simulation

- Random scroll amount per item
- Pause between scrolls
- Human-like patterns

#### Business Hours

- Limits activity to business hours
- Timezone support
- Configurable hours

#### User Agent Rotation

- Random browser identification
- Simulates different devices

**Example**:

```go
stealth := stealth.NewStealthBehavior(config)

// Mouse movement
movement := stealth.SimulateMouseMovement(0, 0, 500, 500)

// Random pause
stealth.RandomPause()

// Check business hours
if stealth.IsBusinessHours() {
    // Proceed with actions
}
```

### 6. Storage (`storage/database.go`)

**Purpose**: Persist data locally with SQLite

**Models**:

```go
type Profile struct {
    ID, FirstName, LastName, Headline, Location, Industry, Company
}

type Connection struct {
    ID, ProfileID, Status, Message, SentAt
}

type Message struct {
    ID, ProfileID, Content, Status, SentAt
}

type ActionLog struct {
    ID, Action, Details, Status, CreatedAt
}

type RateLimit struct {
    ID, Action, Count, Date, Hour, CreatedAt
}
```

**Key Functions**:

- `SaveProfile(profile)` - Save profile
- `SaveConnection(conn)` - Save connection
- `LogAction(action, details, status)` - Log action
- `GetRateLimitCount(action, date, hour)` - Check rate limit
- `IncrementRateLimit(...)` - Increment counter

### 7. Config (`config/config.go`)

**Purpose**: Load and manage application configuration

**Features**:

- YAML file loading
- Environment variable override
- Default values
- Type-safe configuration
- Directory creation

## Mathematical Models

### 1. Bezier Curve (Mouse Movement)

For smooth, natural-looking mouse paths, the implementation uses a quadratic Bezier curve:

$$P(t) = (1-t)^2 P_0 + 2(1-t)t P_c + t^2 P_1$$

Where:

- $P_0$ = start point
- $P_c$ = control point (randomized)
- $P_1$ = end point
- $t \in [0, 1]$ = parameter

**Path Generation**: 20 interpolation points create smooth transitions

### 2. Typing Rhythm

Typing time is calculated as:
$$T_{total} = \sum_{i=0}^{n} (d_i + r_i + p_i)$$

Where:

- $d_i$ = character duration (50-150ms)
- $r_i$ = random thinking pause (every 5-10 chars)
- $p_i$ = typo correction (2% chance, 300-800ms)

### 3. Distance Metric

Euclidean distance between points:
$$d = \sqrt{(x_2-x_1)^2 + (y_2-y_1)^2}$$

### 4. Jitter Calculation

Add natural variation:
$$value_{jittered} = value_{base} + \text{rand}(-jitter\%, +jitter\%)$$

## Database Schema

### SQLite Tables

```sql
-- Profiles (Mock LinkedIn profiles)
CREATE TABLE profiles (
    id INTEGER PRIMARY KEY,
    first_name TEXT,
    last_name TEXT,
    headline TEXT,
    location TEXT,
    industry TEXT,
    company TEXT,
    created_at DATETIME,
    updated_at DATETIME
);

-- Connections (Connection requests)
CREATE TABLE connections (
    id INTEGER PRIMARY KEY,
    profile_id INTEGER,
    status TEXT,
    message TEXT,
    sent_at DATETIME,
    created_at DATETIME,
    updated_at DATETIME
);

-- Messages (Sent messages)
CREATE TABLE messages (
    id INTEGER PRIMARY KEY,
    profile_id INTEGER,
    content TEXT,
    status TEXT,
    sent_at DATETIME,
    created_at DATETIME,
    updated_at DATETIME
);

-- Action Log (All actions logged)
CREATE TABLE action_logs (
    id INTEGER PRIMARY KEY,
    action TEXT,
    details TEXT,
    status TEXT,
    created_at DATETIME
);

-- Rate Limits (Tracking for rate limiting)
CREATE TABLE rate_limits (
    id INTEGER PRIMARY KEY,
    action TEXT,
    count INTEGER,
    date TEXT,
    hour INTEGER,
    created_at DATETIME
);
```

## Rate Limiting Strategy

### Connection Requests

- **Daily Limit**: 50 connections per day
- **Hourly Limit**: 10 connections per hour
- **Cooldown**: 1-5 seconds between requests
- **Soft Limits**: Warnings before hard limits

### Messages

- **Hourly Limit**: 20 messages per hour
- **Content Delay**: 3-8 seconds between messages
- **Typing Time**: Based on message length

### Search

- **Results**: 50 results per search
- **Cooldown**: Built-in delays

## Logging

Structured logging with four levels:

```
DEBUG   - Detailed information for debugging
INFO    - General informational messages
WARN    - Warning messages for issues
ERROR   - Error messages for failures
```

Example output:

```json
{
  "level": "info",
  "timestamp": "2024-01-15T10:30:00Z",
  "message": "Connection request sent",
  "profile_id": 1,
  "status": "pending"
}
```

## Performance Characteristics

| Operation      | Time    | Notes                      |
| -------------- | ------- | -------------------------- |
| Login          | < 100ms | Mock operation             |
| Search         | < 500ms | In-memory filter           |
| Connection     | 2-6s    | Includes delays            |
| Message        | 5-15s   | Includes typing simulation |
| Mouse Path Gen | < 50ms  | 20-point Bezier            |

## Testing

Run tests:

```bash
go test ./...
```

Run specific tests:

```bash
go test ./internal/auth -v
go test ./internal/stealth -v
```

## Ethics & Responsible Use

### ✅ DO Use For:

- Learning automation concepts
- Understanding anti-bot techniques
- Research and education
- Interview preparation
- Building similar tools legally

### ❌ DON'T Use For:

- Real LinkedIn automation
- Spam or harassment
- Violating Terms of Service
- Unauthorized account access
- Commercial purposes on real data

### Legal Considerations

- Check your jurisdiction's laws
- Respect platform Terms of Service
- Don't violate Computer Fraud & Abuse Act (US)
- Follow data protection regulations (GDPR, etc.)

## Future Enhancements (Educational)

- [ ] CAPTCHA simulation
- [ ] IP rotation simulation
- [ ] Proxy support (education only)
- [ ] Browser fingerprinting resistance
- [ ] WebDriver detection evasion
- [ ] More complex action sequences
- [ ] Real-time visualization
- [ ] Custom plugin system

## Contributing

This is an educational project. Contributions are welcome for:

- Educational improvements
- Better documentation
- Additional simulations
- Performance optimizations
- Bug fixes

**Please do not contribute code intended for real-world misuse.**

## Resources

### Browser Automation

- [Selenium Documentation](https://www.selenium.dev/)
- [Puppeteer Docs](https://pptr.dev/)
- [Playwright Guide](https://playwright.dev/)

### Anti-Bot Techniques

- CAPTCHA systems
- Behavior analysis
- Device fingerprinting
- Proxy detection
- WebDriver detection

### Go Resources

- [Go Documentation](https://golang.org/doc/)
- [GORM Guide](https://gorm.io/)
- [Cobra CLI](https://cobra.dev/)

## License

Educational use only. See LICENSE file.

## Support

For questions:

1. Check the README
2. Review code comments
3. Check config examples
4. Run `linkedin-simulator info`

---

**Remember**: This tool is for learning. Use your knowledge responsibly and ethically. 🎓
