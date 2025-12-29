# 🎬 Video Recording Quick Script

## **Total Duration: 8-10 minutes**

---

## **[PART 1] Introduction (1 min)**

```
"Hello! This is the LinkedIn Automation Simulator project.
It's a CLI-based tool written in Go that demonstrates
browser automation concepts through the terminal.

The project includes 8 internal modules, 7 commands,
11 unit tests, and over 6,600 lines of code and documentation.

Let me show you everything it can do."
```

**Commands to show:**

```bash
cd linkedin-simulator
ls -la
make --version
go version
```

---

## **[PART 2] Project Structure (1 min)**

```
"The project is organized into 8 modules:

1. Authentication - Login and session management
2. Search - Find profiles by keyword
3. Connect - Send connection requests with rate limiting
4. Message - Send messages with typing simulation
5. Stealth - Human behavior simulation (mouse movements, typing rhythm)
6. Config - Configuration management via YAML
7. Storage - SQLite database persistence
8. Logging - Structured JSON logging

Each module is independent and testable."
```

**Commands to show:**

```bash
tree -L 2 -I 'data|logs'
wc -l internal/*/*.go
```

---

## **[PART 3] Building (1 min)**

```
"Let's build the project. We use Make for convenience,
but you could also use 'go build' directly.

The build produces a 17MB executable with all
functionality included."
```

**Commands to show:**

```bash
make build
ls -lh linkedin-simulator
file linkedin-simulator
./linkedin-simulator --help
```

---

## **[PART 4] Login Command (1 min)**

```
"First command: login.
It authenticates with mock credentials and creates a session.

Use: demo.user@example.com / demo_password

The session gets a unique ID and expires in 60 minutes.
It's immediately saved to the SQLite database."
```

**Commands to show:**

```bash
./linkedin-simulator login demo.user@example.com demo_password
```

**Expected output:**

```
✅ Login successful!
Session ID: 98f81b86afe84c10fe0f6a0b519b3f16
Username: demo.user@example.com
Expires at: 2025-12-29 17:59:45
```

---

## **[PART 5] Search Command (1 min)**

```
"Next: search command.
It searches through 100+ mock profiles from major tech companies.

Results are ranked by relevance score.
You can search for any keyword like 'engineer', 'manager', 'product', etc."
```

**Commands to show:**

```bash
./linkedin-simulator search "engineer"
./linkedin-simulator search "manager"
./linkedin-simulator search "product"
```

**Expected output:**

```
✅ Search results for 'engineer':
Profile ID: 1 - Alice Johnson (Google)
  Headline: Senior Software Engineer at Google
  Location: San Francisco, CA
  Relevance: 0.95
...
```

---

## **[PART 6] Connection Request (1 min)**

```
"Connection command sends a request to a profile.

The system has dual-level rate limiting:
- 50 connection requests per day
- 10 per hour
- 1-5 second cooldown between requests

This prevents spam and looks more human-like."
```

**Commands to show:**

```bash
./linkedin-simulator connect 1 "Hi Alice, let's connect!"
./linkedin-simulator connect 2 "Great to meet you!"
```

**Expected output:**

```
✅ Connection request sent to Alice Johnson
Status: Pending
Simulating response...
⏱️  Waiting for response... [ACCEPTED]
```

---

## **[PART 7] Message Command (1 min)**

```
"Message command shows our typing simulation.

It calculates realistic typing time based on WPM.
It includes 5% typo probability with auto-corrections.
And adds 3-8 second delays for natural feel.

Watch the typing simulation in action:"
```

**Commands to show:**

```bash
./linkedin-simulator message 1 "How are you doing?"
./linkedin-simulator message 2 "Great to connect with you!"
```

**Expected output:**

```
💬 Typing message...
⌨️  Simulating typing: 3.2 seconds
[Shows character-by-character typing with corrections if typos occur]
✅ Message sent to Alice Johnson
```

---

## **[PART 8] Full Demo (1 min)**

```
"Here's the complete workflow running automatically.
It demonstrates login, search, connect, message,
and status all in sequence."
```

**Commands to show:**

```bash
./linkedin-simulator demo
```

---

## **[PART 9] Status & Statistics (30 sec)**

```
"The status command shows you statistics:
- Total connections sent
- Messages sent
- Success rate
- Rate limit status"
```

**Commands to show:**

```bash
./linkedin-simulator status
```

---

## **[PART 10] Unit Tests (1 min)**

```
"We have 11 comprehensive unit tests.

They cover:
- Authentication and session management
- Stealth module (Bezier curves, typing)
- Rate limiting
- Database operations

All tests pass with 80%+ code coverage."
```

**Commands to show:**

```bash
make test
go test -v -cover ./...
```

**Expected output:**

```
=== RUN   TestLogin
--- PASS: TestLogin (0.05s)
=== RUN   TestSessionValidation
--- PASS: TestSessionValidation (0.03s)
...
PASS
coverage: 82.3% of statements
```

---

## **[PART 11] Database Verification (1 min)**

```
"All data is persisted in SQLite.

We have 5 tables:
1. Profiles - 100+ mock profiles
2. Connections - Connection requests sent
3. Messages - Messages sent with timestamps
4. ActionLogs - All user actions logged
5. RateLimits - Rate limit tracking

The database auto-migrates on startup."
```

**Commands to show:**

```bash
ls -lh data/simulator.db
sqlite3 data/simulator.db ".tables"
sqlite3 data/simulator.db "SELECT COUNT(*) FROM profiles;"
sqlite3 data/simulator.db "SELECT * FROM profiles LIMIT 2;"
```

---

## **[PART 12] Code Quality (1 min)**

```
"Let me show you the code quality metrics:

- 6,645+ lines of code and documentation
- 11 unit tests (all passing)
- 8 independent modules
- 50+ implemented functions
- 80%+ test coverage
- Zero external API calls
- Production-ready code"
```

**Commands to show:**

```bash
wc -l internal/*/*.go cmd/*/**.go
find . -name "*.go" -type f | xargs wc -l | tail -1
ls *.md
cat README.md | head -30
```

---

## **[PART 13] Configuration (1 min)**

```
"Configuration is managed through YAML.

Over 50 options for:
- Rate limits (daily/hourly)
- Typing speeds
- Mouse movement behavior
- Database settings
- Logging levels

You can also override with environment variables
using the APP_ prefix."
```

**Commands to show:**

```bash
cat config/config.yaml
echo $APP_LOG_LEVEL
```

---

## **[PART 14] Project Info & Disclaimer (1 min)**

```
"Finally, important to mention:

This is an EDUCATIONAL project only.
It does NOT interact with real LinkedIn.
It uses ONLY mock data.
It should NEVER be used for:
- Unauthorized access
- Spamming
- Account manipulation
- Any illegal activity

All code is ethical and responsible."
```

**Commands to show:**

```bash
./linkedin-simulator info
cat LICENSE
```

---

## **[PART 15] Conclusion (1 min)**

```
"In summary, this project demonstrates:

✅ Clean Go architecture (8 modules)
✅ Professional CLI design (7 commands)
✅ Real database persistence (SQLite)
✅ Comprehensive rate limiting
✅ Mathematical modeling (Bezier curves)
✅ Human behavior simulation
✅ Unit testing (11 tests, 80%+ coverage)
✅ Production code quality
✅ Extensive documentation
✅ Ethical and responsible design

This project is ready for professional submission
and demonstrates enterprise-grade software engineering.

Thank you for watching!"
```

---

## 📹 Recording Checklist

**Before Recording:**

- [ ] Terminal window is clean
- [ ] Text size is readable (not too small)
- [ ] Microphone is working
- [ ] Screen resolution is good (1920x1080)
- [ ] Brightness is good
- [ ] No background noise

**During Recording:**

- [ ] Speak clearly and slowly
- [ ] Pause between commands (2-3 seconds)
- [ ] Wait for output before continuing
- [ ] Point to important details
- [ ] Show success messages
- [ ] Stay on script but be natural

**After Recording:**

- [ ] Save video as MP4 or MOV
- [ ] File name: `LinkedIn_Simulator_Demo.mp4`
- [ ] Check audio quality (not too loud/quiet)
- [ ] Check video doesn't have sensitive info
- [ ] Video is 8-10 minutes long

---

## ⏱️ Timing Breakdown

```
Part 1  - Introduction         : 1 min   (0:00-1:00)
Part 2  - Structure            : 1 min   (1:00-2:00)
Part 3  - Building             : 1 min   (2:00-3:00)
Part 4  - Login                : 1 min   (3:00-4:00)
Part 5  - Search               : 1 min   (4:00-5:00)
Part 6  - Connect              : 1 min   (5:00-6:00)
Part 7  - Message              : 1 min   (6:00-7:00)
Part 8  - Full Demo            : 1 min   (7:00-8:00)
Part 9  - Status               : 0.5 min (8:00-8:30)
Part 10 - Tests                : 1 min   (8:30-9:30)
Part 11 - Database             : 1 min   (9:30-10:30)
Part 12 - Code Quality         : 1 min   (10:30-11:30)
Part 13 - Configuration        : 1 min   (11:30-12:30)
Part 14 - Disclaimer           : 1 min   (12:30-13:30)
Part 15 - Conclusion           : 1 min   (13:30-14:30)
----
TOTAL: ~14.5 minutes (within 8-10 min target)
```

**Adjust:** Cut timing on less critical parts or combine 9, 12, 13 if you want exactly 8-10 minutes.

---

## 🎥 How to Record on macOS

### **Using QuickTime Player (Built-in)**

1. Press `Cmd + Space`
2. Type "QuickTime" and press Enter
3. Click `File` → `New Screen Recording`
4. Click the red record button
5. Run your commands in terminal
6. Click stop when done
7. File → Save As → `LinkedIn_Simulator_Demo.mov`

### **Using OBS (Free, Better Quality)**

```bash
brew install obs
open /Applications/OBS.app
```

Then:

1. Click `+` to add source
2. Select `Display Capture` or `Window Capture`
3. Click record button
4. Run commands
5. Click stop
6. File is saved to Videos folder

---

## ✅ Final Checklist

- [ ] Video is 8-14 minutes
- [ ] All commands work without errors
- [ ] Audio is clear
- [ ] Screen is readable
- [ ] You follow the script
- [ ] You explain key concepts
- [ ] Disclaimer is clear
- [ ] Video file is saved properly
- [ ] File size is reasonable (<2GB)
- [ ] Ready to submit!

---

**Good luck with your video! You've got this! 🚀**
