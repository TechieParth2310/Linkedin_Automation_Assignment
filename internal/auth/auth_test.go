package auth

import (
	"testing"

	"github.com/educational/linkedin-simulator/internal/config"
)

func TestLogin(t *testing.T) {
	cfg := &config.AuthConfig{
		Username:          "demo.user@example.com",
		Password:          "demo_password",
		SessionTimeoutMin: 60,
		MockUserAgent:     "Mozilla/5.0",
	}

	auth := NewAuthenticator(cfg)

	// Test valid login
	session, err := auth.Login("demo.user@example.com", "demo_password")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	if session == nil {
		t.Fatal("Session should not be nil")
	}

	if session.Username != "demo.user@example.com" {
		t.Errorf("Expected username 'demo.user@example.com', got '%s'", session.Username)
	}

	if session.SessionID == "" {
		t.Error("Session ID should not be empty")
	}

	if !session.IsActive {
		t.Error("Session should be active")
	}

	// Test session validity
	if !auth.IsSessionValid() {
		t.Error("Session should be valid")
	}

	// Test logout
	err = auth.Logout()
	if err != nil {
		t.Fatalf("Logout failed: %v", err)
	}

	if auth.IsSessionValid() {
		t.Error("Session should be invalid after logout")
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	cfg := &config.AuthConfig{
		Username:          "demo.user@example.com",
		Password:          "demo_password",
		SessionTimeoutMin: 60,
		MockUserAgent:     "Mozilla/5.0",
	}

	auth := NewAuthenticator(cfg)

	// Test invalid credentials
	_, err := auth.Login("wrong@example.com", "wrong_password")
	if err == nil {
		t.Error("Expected error for invalid credentials")
	}
}

func TestSessionRefresh(t *testing.T) {
	cfg := &config.AuthConfig{
		Username:          "demo.user@example.com",
		Password:          "demo_password",
		SessionTimeoutMin: 60,
		MockUserAgent:     "Mozilla/5.0",
	}

	auth := NewAuthenticator(cfg)

	// Login
	_, err := auth.Login("demo.user@example.com", "demo_password")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	originalExpiry := auth.GetCurrentSession().ExpiresAt

	// Refresh session
	err = auth.RefreshSession()
	if err != nil {
		t.Fatalf("Refresh failed: %v", err)
	}

	newExpiry := auth.GetCurrentSession().ExpiresAt
	if newExpiry.Before(originalExpiry) {
		t.Error("Session expiry should be extended")
	}
}
