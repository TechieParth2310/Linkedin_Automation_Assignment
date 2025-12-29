# All Functions & Modules in LinkedIn Simulator

## PROJECT OVERVIEW
- **Type**: CLI Tool (Command-Line Interface) - NOT a web app
- **Language**: Go 1.21
- **Total Files**: 31
- **Lines of Code**: 6,645
- **Modules**: 8 internal packages
- **CLI Commands**: 7 commands

---

## 🏗️ ARCHITECTURE (8 Internal Modules)

### 1. **Authentication Module** (`internal/auth/authenticator.go`)

**Functions:**
- `Login(username, password)` - Creates mock session
- `GetCurrentSession()` - Returns active session
- `IsSessionValid()` - Checks if session is active
- `RefreshSession()` - Extends session timeout
- `Logout()` - Invalidates session
- `GenerateMockHTMLLoginPage()` - Returns mock HTML login page

**What it does:**
- Simulates LinkedIn login with credentials
- Generates unique session IDs
- Manages session expiration (60 minutes)
- Validates user credentials

**Data it returns:**
```
SessionID: 98f81b86afe84c10fe0f6a0b519b3f16
Username: demo.user@example.com
IsActive: true
ExpiresAt: 2025-12-29 17:59:45
```

---

### 2. **Search Module** (`internal/search/searcher.go`)

**Functions:**
- `Search(query, limit)` - Finds profiles by keyword
- `SearchByKeyword(keyword)` - Searches with single keyword
- `GetRandomProfiles(count)` - Gets random profiles
- `LoadMockProfiles(file)` - Loads profiles from JSON
- `GenerateMockProfiles()` - Creates 100+ test profiles

**What it does:**
- Searches 100+ mock profiles
- Ranks results by relevance score
- Returns profiles from tech companies (Google, Amazon, Microsoft, Apple, Netflix, Tesla)
- Supports multiple search keywords

**Data it returns:**
```
Profile {
  ID: 1
  FirstName: "Alice"
  LastName: "Johnson"
  Headline: "Senior Software Engineer at Google"
  Location: "San Francisco, CA"
  Company: "Google"
  Relevance: 0.95
}
```

---

### 3. **Connection Module** (`internal/connect/connector.go`)

**Functions:**
- `SendConnectionRequest(profileID, message)` - Sends connection request
- `GetPendingConnections()` - Lists pending requests
- `GetAcceptedConnections()` - Lists accepted connections
- `CanSendMoreRequests()` - Checks rate limits
- `WaitBetweenActions()` - Applies cooldown (1-5 seconds)
- `InterpolateMessage(message)` - Customizes message template
- `GetConnectionStats()` - Returns connection statistics

**Rate Limiting:**
- Daily: 50 connections/day
- Hourly: 10 connections/hour
- Cooldown: 1-5 seconds between requests

**What it does:**
- Simulates sending LinkedIn connection requests
- Enforces rate limiting
- Simulates acceptance/rejection after random delay
- Tracks connection status (pending/accepted/rejected)

**Data it stores:**
```
Connection {
  ID: 1
  ProfileID: 1
  Message: "Hi, let's connect!"
  Status: "pending"
  SentAt: 2025-12-29 17:59:45
  AcceptedAt: null
}
```

---

### 4. **Message Module** (`internal/message/messenger.go`)

**Functions:**
- `SendMessage(profileID, content)` - Sends message
- `SendTemplateMessage(profileID, templateName, variables)` - Uses template
- `GeneratePersonalizedMessage(profileID)` - Creates custom message
- `SimulateTyping(content)` - Calculates typing time
- `GetMessageStats()` - Returns message statistics

**Typing Simulation:**
- Base: 50-150ms per character
- Typo probability: 5%
- Correction delay: 300-500ms
- Message delay: 3-8 seconds

**Rate Limiting:**
- 20 messages per hour

**What it does:**
- Simulates realistic message typing
- Includes typo corrections
- Applies natural delays
- Uses message templates with variable substitution
- Enforces hourly rate limits

**Data it returns:**
```
Message {
  ID: 1
  ProfileID: 1
  Content: "Hello there!"
  TypingTime: 5.2  // seconds
  SentAt: 2025-12-29 17:59:45
}
```

---

### 5. **Stealth Module** (`internal/stealth/stealth.go`)

**Functions:**

#### Mouse Movement (Bezier Curves)
- `SimulateMouseMovement(start, end, duration)` - Creates curved path
- `GenerateBezierCurve(start, end, control)` - Quadratic Bezier formula
- `DistanceBetweenPoints(p1, p2)` - Calculates distance
- `PathLength(points)` - Total path distance

#### Typing
- `SimulateTypingRhythm(content)` - Natural typing delays
- `CalculateTypingTime(wpm, content)` - Time calculation

#### Behavior
- `RandomPause()` - 100-500ms delay
- `IsBusinessHours(time)` - Checks 09:00-17:00 window
- `CalculateJitter(value)` - Adds ±10% variance
- `GetRandomUserAgent()` - Rotates 5 browsers
- `SimulateActivityPattern()` - Random activity pattern

**Mathematical Models:**
```
Bezier Curve: P(t) = (1-t)²·P₀ + 2·(1-t)·t·Pc + t²·P₁

Typing Time: 
- Base: 60 WPM (words per minute)
- Per char: 50-150ms
- With typos: +5% probability, 300-500ms correction

Jitter: value ± 10% random variance

Business Hours: 09:00-17:00 (configurable)
```

**What it does:**
- Simulates human-like mouse movement using Bezier curves
- Natural typing with pauses and corrections
- Business hours restrictions
- User agent rotation (Chrome, Firefox, Safari, Edge, Opera)
- Random activity patterns

---

### 6. **Configuration Module** (`internal/config/config.go`)

**Functions:**
- `Load(configPath)` - Loads YAML config
- `EnsureDataDirectories()` - Creates needed folders
- `SetDefaults()` - Applies default values
- `ParseYAML(data)` - Parses configuration

**Configuration Options (50+):**
```yaml
app:
  name: "LinkedIn Simulator"
  version: "1.0.0"

logging:
  level: "info"           # debug, info, warn, error
  format: "json"          # json or text

database:
  driver: "sqlite"
  path: "./data/simulator.db"

connect:
  max_per_day: 50         # Daily limit
  max_per_hour: 10        # Hourly limit
  cooldown_ms: 1000       # Minimum wait

message:
  max_per_hour: 20        # Hourly limit
  typing_speed_wpm: 60    # Words per minute

stealth:
  business_hours_start: "09:00"
  business_hours_end: "17:00"
```

**What it does:**
- Loads configuration from YAML files
- Supports environment variable overrides (APP_ prefix)
- Provides type-safe config access
- Creates necessary data directories

---

### 7. **Storage Module** (`internal/storage/database.go`)

**Functions:**
- `InitDatabase()` - Creates/opens SQLite database
- `SaveProfile(profile)` - Stores profile
- `GetProfile(id)` - Retrieves profile
- `GetAllProfiles()` - Gets all profiles
- `SaveConnection(connection)` - Stores connection request
- `SaveMessage(message)` - Stores message
- `LogAction(action)` - Records action in log
- `IncrementRateLimit(key)` - Updates rate limit counter
- `GetRateLimitCount(key)` - Gets limit count
- `GetActionCount(action)` - Counts actions

**Database Tables (5 models):**

```sql
Profiles:
  - id, first_name, last_name, headline
  - location, industry, company, created_at

Connections:
  - id, profile_id, message, status
  - sent_at, accepted_at, rejected_at

Messages:
  - id, profile_id, content, typing_time
  - sent_at, created_at

ActionLogs:
  - id, action_type, user_id
  - timestamp, description

RateLimits:
  - id, key, count, reset_at
```

**What it does:**
- Stores data in local SQLite database
- Auto-migrates schema on startup
- Tracks all profiles, connections, messages
- Maintains action logs
- Enforces rate limit counters

---

### 8. **Logging Module** (`internal/logging/logger.go`)

**Functions:**
- `InitLogger(level)` - Sets up logging
- `Debug(message)` - Debug level log
- `Info(message)` - Info level log
- `Warn(message)` - Warning level log
- `Error(message)` - Error level log
- `Fatal(message)` - Fatal error log

**Log Levels:**
- `DEBUG` - Detailed information
- `INFO` - General information
- `WARN` - Warning messages
- `ERROR` - Error messages

**Log Format:**
```json
{
  "level": "info",
  "ts": 1767007785.7827,
  "caller": "logging/logger.go:54",
  "msg": "Login successful",
  "session_id": "98f81b86afe84c10fe0f6a0b519b3f16"
}
```

**What it does:**
- Provides structured logging using Zap
- JSON and text format support
- Color-coded console output
- File rotation for log files

---

## 🖥️ CLI APPLICATION (`cmd/linkedin-simulator/main.go`)

### 7 CLI Commands:

```bash
1. login [username] [password]
   → Creates mock session
   → Returns session ID, username, expiry

2. search [keyword]
   → Finds matching profiles
   → Returns top 5 results with relevance score

3. connect [profile-id] [message]
   → Sends connection request
   → Enforces rate limits
   → Returns confirmation

4. message [profile-id] [content]
   → Sends message with typing simulation
   → Calculates typing time
   → Returns message confirmation

5. status
   → Shows current session info
   → Connection statistics
   → Message count
   → Configuration

6. demo
   → Runs complete workflow:
     1. Login
     2. Search
     3. Connect
     4. Message
     5. Show status

7. info
   → Displays project information
   → Educational disclaimer
   → Features overview
   → Usage examples
```

---

## 📊 EXAMPLE WORKFLOW

### Scenario: Complete User Journey

```bash
# 1. Start
$ ./linkedin-simulator login demo.user@example.com demo_password
✅ Login successful!
Session ID: 98f81b86afe84c10fe0f6a0b519b3f16

# 2. Search
$ ./linkedin-simulator search "software engineer"
Found 15 profiles:
  1. Alice Johnson (Google) - 0.95 relevance
  2. Bob Smith (Microsoft) - 0.88 relevance
  ...

# 3. Connect
$ ./linkedin-simulator connect 1 "Hi Alice!"
✅ Connection request sent to Alice Johnson
Status: Pending (simulating response...)

# 4. Message
$ ./linkedin-simulator message 1 "How are you doing?"
Typing simulation: 3.2 seconds
✅ Message sent!

# 5. Check Status
$ ./linkedin-simulator status
Current User: demo.user@example.com
Connections: Pending=1, Accepted=0, Rejected=0
Messages: 1 sent
Last Activity: 2025-12-29 17:59:45

# 6. Or Run Everything at Once
$ ./linkedin-simulator demo
Executing full demo workflow...
[Shows all steps above automatically]
```

---

## 📊 KEY STATISTICS

| Component | Count | Details |
|-----------|-------|---------|
| Total Files | 31 | Code, docs, config |
| Lines of Code | 6,645 | All code + docs |
| Go Files | 11 | Application code |
| Test Functions | 11 | Unit tests |
| Mock Profiles | 100+ | Test data |
| Commands | 7 | CLI commands |
| Modules | 8 | Internal packages |
| Database Models | 5 | Storage tables |
| Rate Limits | 3 | Connect (50/d, 10/h), Message (20/h) |

---

## ✅ WHAT'S WORKING

- ✅ Login/Authentication - Creates sessions
- ✅ Search - Finds profiles, scores relevance
- ✅ Connections - Sends requests, rate limited
- ✅ Messages - Types naturally, applies delays
- ✅ Stealth - Bezier curves, user agents
- ✅ Logging - JSON structured logs
- ✅ Configuration - YAML + env vars
- ✅ Storage - SQLite database
- ✅ Tests - 11 unit tests passing

---

## 🚀 NO FRONTEND NEEDED

This is **pure backend logic** demonstrated through **CLI commands**.

You don't build:
- ❌ HTML/CSS/JavaScript
- ❌ Web server
- ❌ API endpoints
- ❌ Database UI

You just run commands and see text output!

---

## 📝 READY TO SUBMIT?

YES! The project is:
- ✅ Complete with all 8 modules
- ✅ Tested with 11 unit tests
- ✅ Fully documented
- ✅ Working and verified
- ✅ Ready for assignment submission

Just show this to your instructor:
```bash
cd linkedin-simulator
./linkedin-simulator demo
```

Everything works! 🎉
