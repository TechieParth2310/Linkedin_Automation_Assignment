# Contributing to LinkedIn Simulator

**⚠️ IMPORTANT: This is an EDUCATIONAL PROJECT ONLY**

Before contributing, please understand:

- This project is purely for learning browser automation concepts
- It is NOT intended for use with real LinkedIn services
- All contributions must maintain the educational and simulation-only nature
- Never contribute features designed to bypass real authentication systems
- All code must be clearly documented as simulation/mock

## Code of Conduct

We are committed to providing a welcoming and inclusive environment. All contributors are expected to:

1. **Respect the Educational Purpose**: This is a learning tool, not a production system
2. **Maintain Ethical Standards**: No real-world exploitation code
3. **Document Clearly**: Clearly mark mock/simulated behavior
4. **Be Respectful**: Treat all contributors with respect
5. **Follow Guidelines**: Adhere to this contributing guide

## How to Contribute

### 1. Report Issues

If you find bugs or have suggestions:

1. Check existing issues to avoid duplicates
2. Create a new issue with:
   - Clear title and description
   - Steps to reproduce (for bugs)
   - Expected vs actual behavior
   - Your environment (Go version, OS, etc.)

### 2. Submit Code

#### Setup Development Environment

```bash
# Clone the repository
git clone https://github.com/yourname/linkedin-simulator.git
cd linkedin-simulator

# Install dependencies
make init

# Create feature branch
git checkout -b feature/your-feature-name
```

#### Code Standards

**Go Code Style:**

- Follow standard Go conventions (gofmt, go vet)
- Use `make fmt` before committing
- Keep functions small and focused
- Write clear variable names
- Add comments for public functions/types

**Example:**

```go
// ProcessProfile handles mock profile processing.
// It updates the local cache without real LinkedIn interaction.
func (s *Searcher) ProcessProfile(p Profile) error {
    if p.ID == "" {
        return errors.New("profile ID cannot be empty")
    }

    s.cache[p.ID] = p
    return nil
}
```

**Testing Requirements:**

- Write tests for new functionality
- Maintain 80%+ code coverage
- Run `make test-cover` before submitting
- Include both happy path and error cases

**Example Test:**

```go
func TestProcessProfileValid(t *testing.T) {
    s := &Searcher{cache: make(map[string]Profile)}

    p := Profile{ID: "123", FirstName: "John"}
    err := s.ProcessProfile(p)

    require.NoError(t, err)
    require.Equal(t, p, s.cache["123"])
}

func TestProcessProfileEmptyID(t *testing.T) {
    s := &Searcher{cache: make(map[string]Profile)}

    p := Profile{ID: "", FirstName: "John"}
    err := s.ProcessProcess(p)

    require.Error(t, err)
}
```

#### Documentation

- Update README.md if adding features
- Document configuration options in comments
- Add examples for new commands
- Include algorithm explanations if using math

#### Commit Guidelines

```bash
# Good commit messages
git commit -m "feat: add rate limit reset command"
git commit -m "fix: correct Bezier curve interpolation"
git commit -m "docs: expand stealth module explanation"
git commit -m "test: add coverage for message templates"

# Format: <type>: <subject>
# Types: feat, fix, docs, test, refactor, perf, chore
```

### 3. Pull Request Process

1. **Before Submitting:**

   ```bash
   make fmt        # Format code
   make lint       # Run linter
   make test       # Run tests
   make test-cover # Check coverage
   ```

2. **Create Pull Request:**

   - Base branch: `main`
   - Clear title and description
   - Link related issues
   - Include testing information

3. **PR Description Template:**

   ```markdown
   ## Description

   Brief explanation of changes

   ## Type of Change

   - [ ] Bug fix
   - [ ] New feature
   - [ ] Documentation update
   - [ ] Performance improvement

   ## Testing

   - [ ] Unit tests added
   - [ ] Integration tested
   - [ ] Coverage: XX%

   ## Checklist

   - [ ] Code formatted with gofmt
   - [ ] Tests pass locally
   - [ ] README updated (if needed)
   - [ ] Commits are clear and atomic
   ```

## Development Workflow

### Project Structure

```
linkedin-simulator/
├── cmd/                 # CLI entry points
├── internal/            # Core modules
│   ├── auth/           # Authentication module
│   ├── search/         # Search functionality
│   ├── connect/        # Connection requests
│   ├── message/        # Messaging
│   ├── stealth/        # Anti-detection techniques
│   ├── config/         # Configuration
│   ├── storage/        # Database layer
│   └── logging/        # Logging setup
├── config/             # Configuration files
├── tests/              # Test files
├── data/               # Mock data and database
└── Makefile           # Build commands
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run specific package
go test ./internal/auth

# Run with coverage
go test -cover ./...

# Run with verbose output
go test -v ./...

# Run benchmarks
go test -bench=. ./...
```

### Common Tasks

```bash
# Build application
make build

# Run demo
make demo

# Format code
make fmt

# Run linter
make lint

# Clean artifacts
make clean

# Generate documentation
make docs
```

## Contribution Ideas

### Easy Contributions (Good for Beginners)

1. **Documentation**

   - Improve README clarity
   - Add more examples
   - Create tutorial guides
   - Fix typos

2. **Tests**

   - Increase test coverage
   - Add edge case tests
   - Write integration tests

3. **Configuration**
   - Add new mock profiles
   - Expand sample configurations
   - Add config validation

### Medium Contributions

1. **Features**

   - Add new search filters
   - Implement message scheduling
   - Add report generation
   - Expand mock data generation

2. **Infrastructure**
   - Improve error handling
   - Add logging improvements
   - Optimize database queries
   - Add metrics/monitoring

### Advanced Contributions

1. **Algorithms**

   - Improve behavior simulation
   - Enhance Bezier curves
   - Add more stealth techniques
   - Implement advanced typing patterns

2. **Architecture**
   - Add plugin system
   - Implement caching layer
   - Create API interface
   - Add event system

## Review Process

### What Reviewers Look For

1. **Code Quality**

   - Follows Go conventions
   - Clear and readable
   - Proper error handling
   - Good test coverage

2. **Functionality**

   - Works as described
   - Handles edge cases
   - No performance regressions
   - Maintains educational nature

3. **Documentation**

   - Clear commit messages
   - Updated relevant docs
   - Comments where needed
   - Examples provided

4. **Ethics**
   - No real-world exploitation
   - Clearly marked as simulation
   - No real LinkedIn interaction
   - Educational value maintained

### Feedback Guidelines

- **Giving feedback:** Be constructive and helpful
- **Receiving feedback:** Be open and appreciate suggestions
- **Discussions:** Keep conversations respectful and technical

## Setting Up Your Environment

### Prerequisites

```bash
# Go 1.21 or later
go version

# Git
git version

# Make
make --version
```

### VS Code Setup (Recommended)

Install extensions:

- Go (golang.go)
- Error Lens (usernamehero.errorlens)
- Test Explorer (golang.test-explorer)

### Editor Configuration

Create `.vscode/settings.json`:

```json
{
  "go.lintOnSave": "package",
  "go.lintTool": "golangci-lint",
  "go.lintArgs": ["--deadline=5m"],
  "[go]": {
    "editor.formatOnSave": true,
    "editor.codeActionsOnSave": {
      "source.organizeImports": true
    }
  }
}
```

## Getting Help

- **Questions?** Open a discussion in Issues
- **Stuck?** Check existing issues and README
- **Want to discuss?** Create a Discussion thread
- **Found something?** Create an issue with details

## Recognition

We appreciate all contributions! Contributors will be:

- Added to CONTRIBUTORS.md
- Credited in release notes
- Recognized for major features

## Resources

- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Go Effective Code](https://golang.org/doc/effective_go)
- [Standard Library Documentation](https://golang.org/pkg/)
- [Cobra Documentation](https://cobra.dev/)
- [GORM Documentation](https://gorm.io/)

## License

By contributing, you agree that your contributions will be licensed under the same license as the project (MIT).

## Final Notes

Remember: **This is an educational project.** All contributions should:

✅ Enhance learning value
✅ Improve code quality
✅ Maintain ethical standards
✅ Follow best practices
✅ Respect the simulation-only nature

Thank you for contributing! 🎉
