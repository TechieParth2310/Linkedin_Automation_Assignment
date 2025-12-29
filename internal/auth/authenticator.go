package auth

import (
	"crypto/md5"
	"fmt"
	"math/rand"
	"time"

	"github.com/educational/linkedin-simulator/internal/config"
	"github.com/educational/linkedin-simulator/internal/logging"
)

// Session represents a mock LinkedIn session
type Session struct {
	SessionID    string
	Username     string
	CreatedAt    time.Time
	ExpiresAt    time.Time
	IsActive     bool
	LastActivity time.Time
}

// Authenticator handles authentication simulation
type Authenticator struct {
	config  *config.AuthConfig
	session *Session
}

// NewAuthenticator creates a new authenticator instance
func NewAuthenticator(cfg *config.AuthConfig) *Authenticator {
	return &Authenticator{
		config: cfg,
	}
}

// Login simulates a login to LinkedIn
// Returns a mock session token
func (a *Authenticator) Login(username, password string) (*Session, error) {
	logging.Info("Mock login attempt", "username", username)

	// Validate credentials (mock validation)
	if !a.validateCredentials(username, password) {
		logging.Warn("Invalid credentials provided", "username", username)
		return nil, fmt.Errorf("invalid credentials")
	}

	// Create mock session
	sessionID := a.generateSessionID(username)
	now := time.Now()
	expiresAt := now.Add(time.Duration(a.config.SessionTimeoutMin) * time.Minute)

	session := &Session{
		SessionID:    sessionID,
		Username:     username,
		CreatedAt:    now,
		ExpiresAt:    expiresAt,
		IsActive:     true,
		LastActivity: now,
	}

	a.session = session
	logging.Info("Mock login successful", "username", username, "session_id", sessionID)

	return session, nil
}

// GetCurrentSession returns the current session
func (a *Authenticator) GetCurrentSession() *Session {
	return a.session
}

// IsSessionValid checks if the current session is still valid
func (a *Authenticator) IsSessionValid() bool {
	if a.session == nil {
		return false
	}

	if !a.session.IsActive {
		return false
	}

	if time.Now().After(a.session.ExpiresAt) {
		logging.Warn("Session expired", "session_id", a.session.SessionID)
		a.session.IsActive = false
		return false
	}

	return true
}

// RefreshSession refreshes the current session
func (a *Authenticator) RefreshSession() error {
	if a.session == nil {
		return fmt.Errorf("no active session")
	}

	a.session.ExpiresAt = time.Now().Add(time.Duration(a.config.SessionTimeoutMin) * time.Minute)
	a.session.LastActivity = time.Now()

	logging.Debug("Session refreshed", "session_id", a.session.SessionID)
	return nil
}

// Logout simulates a logout
func (a *Authenticator) Logout() error {
	if a.session == nil {
		return nil
	}

	a.session.IsActive = false
	logging.Info("Mock logout successful", "session_id", a.session.SessionID)
	a.session = nil
	return nil
}

// validateCredentials performs mock credential validation
func (a *Authenticator) validateCredentials(username, password string) bool {
	// In a mock scenario, we accept configured credentials
	// This is purely for simulation
	if username == a.config.Username && password == a.config.Password {
		return true
	}

	// Also accept demo credentials for testing
	if username == "demo.user@example.com" && password == "demo_password" {
		return true
	}

	return false
}

// generateSessionID generates a mock session ID
func (a *Authenticator) generateSessionID(username string) string {
	// Create a deterministic but unique session ID
	data := fmt.Sprintf("%s-%d-%d", username, time.Now().UnixNano(), rand.Intn(10000))
	hash := md5.Sum([]byte(data))
	return fmt.Sprintf("%x", hash)
}

// GetMockHTML returns mock LinkedIn login page HTML
func GetMockLoginPageHTML() string {
	return `
<!DOCTYPE html>
<html>
<head>
    <title>LinkedIn - Mock Login</title>
    <style>
        body { font-family: Arial, sans-serif; background: #f5f5f5; }
        .login-container { max-width: 400px; margin: 100px auto; background: white; padding: 40px; border-radius: 5px; }
        input { width: 100%; padding: 10px; margin: 10px 0; border: 1px solid #ccc; }
        button { width: 100%; padding: 10px; background: #0a66c2; color: white; border: none; cursor: pointer; }
    </style>
</head>
<body>
    <div class="login-container">
        <h1>LinkedIn Mock Simulator</h1>
        <p><strong>⚠️ EDUCATIONAL PURPOSE ONLY</strong></p>
        <p>This is a simulated login screen for educational purposes.</p>
        <form>
            <input type="email" placeholder="Email" value="demo.user@example.com" />
            <input type="password" placeholder="Password" value="demo_password" />
            <button type="submit">Sign in</button>
        </form>
        <p style="font-size: 12px; color: #666; margin-top: 20px;">
            Mock credentials: demo.user@example.com / demo_password
        </p>
    </div>
</body>
</html>
`
}
