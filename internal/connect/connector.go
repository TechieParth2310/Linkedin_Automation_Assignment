package connect

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/educational/linkedin-simulator/internal/config"
	"github.com/educational/linkedin-simulator/internal/logging"
	"github.com/educational/linkedin-simulator/internal/storage"
)

// ConnectRequest represents a connection request
type ConnectRequest struct {
	ProfileID uint
	Message   string
	SentAt    time.Time
	Status    string // pending, accepted, rejected
}

// Connector handles connection request simulation
type Connector struct {
	config *config.ConnectConfig
	db     *storage.Database
}

// NewConnector creates a new connector instance
func NewConnector(cfg *config.ConnectConfig, db *storage.Database) *Connector {
	return &Connector{
		config: cfg,
		db:     db,
	}
}

// SendConnectionRequest sends a mock connection request
func (c *Connector) SendConnectionRequest(profileID uint, customMessage string) error {
	logging.Info("Sending connection request", "profile_id", profileID)

	// Check rate limits
	if err := c.checkRateLimit(); err != nil {
		logging.Warn("Rate limit exceeded", "error", err)
		return err
	}

	// Prepare message
	message := customMessage
	if message == "" {
		message = c.config.DefaultMessage
	}

	// Simulate connection request
	request := &ConnectRequest{
		ProfileID: profileID,
		Message:   message,
		SentAt:    time.Now(),
		Status:    "pending",
	}

	// Save to database
	conn := &storage.Connection{
		ProfileID: profileID,
		Status:    request.Status,
		Message:   request.Message,
		SentAt:    request.SentAt,
	}

	if err := c.db.SaveConnection(conn); err != nil {
		logging.Error("Failed to save connection request", "error", err)
		return err
	}

	// Simulate acceptance/rejection
	go c.simulateResponse(conn.ID, profileID)

	logging.Info("Connection request sent", "profile_id", profileID, "status", "pending")
	return nil
}

// GetPendingConnections returns pending connection requests
func (c *Connector) GetPendingConnections(limit int) ([]storage.Connection, error) {
	return c.db.GetConnectionsByStatus("pending", limit)
}

// GetAcceptedConnections returns accepted connections
func (c *Connector) GetAcceptedConnections(limit int) ([]storage.Connection, error) {
	return c.db.GetConnectionsByStatus("accepted", limit)
}

// InterpolateMessage replaces variables in message template
func (c *Connector) InterpolateMessage(template string, firstName, lastName, company string) string {
	result := template
	result = strings.ReplaceAll(result, "{firstName}", firstName)
	result = strings.ReplaceAll(result, "{lastName}", lastName)
	result = strings.ReplaceAll(result, "{company}", company)
	return result
}

// checkRateLimit checks if we're within rate limits
func (c *Connector) checkRateLimit() error {
	// Get today's date
	now := time.Now()
	date := now.Format("2006-01-02")
	hour := now.Hour()

	// Check daily limit
	dayCount, err := c.db.GetActionCount(date)
	if err != nil {
		return err
	}

	if dayCount >= c.config.MaxConnectionsPerDay {
		return fmt.Errorf("daily connection limit exceeded: %d/%d", dayCount, c.config.MaxConnectionsPerDay)
	}

	// Check hourly limit
	hourCount, err := c.db.GetRateLimitCount("connect", date, hour)
	if err != nil {
		return err
	}

	if hourCount >= c.config.MaxConnectionRequestsPerHour {
		return fmt.Errorf("hourly connection limit exceeded: %d/%d", hourCount, c.config.MaxConnectionRequestsPerHour)
	}

	// Increment counters
	if err := c.db.IncrementRateLimit("connect", date, hour); err != nil {
		return err
	}

	if err := c.db.LogAction("connect", fmt.Sprintf("profile_id: %d", 0), "success"); err != nil {
		return err
	}

	return nil
}

// simulateResponse simulates response to connection request after a random delay
func (c *Connector) simulateResponse(connID uint, profileID uint) {
	// Random delay between 1 minute and 24 hours
	delay := time.Duration(rand.Intn(86400)+60) * time.Second

	time.Sleep(delay)

	// Simulate acceptance probability (70% accept, 30% reject)
	accepted := rand.Float64() < 0.7

	var status string
	if accepted {
		status = "accepted"
	} else {
		status = "rejected"
	}

	logging.Info("Connection response simulated", "profile_id", profileID, "status", status)
}

// WaitBetweenActions applies a random delay between actions
func (c *Connector) WaitBetweenActions() {
	minMs := c.config.CooldownMinMs
	maxMs := c.config.CooldownMaxMs
	delay := time.Duration(rand.Intn(maxMs-minMs)+minMs) * time.Millisecond
	time.Sleep(delay)
	logging.Debug("Cooldown applied", "delay_ms", delay.Milliseconds())
}

// CanSendMoreRequests checks if we can send more requests
func (c *Connector) CanSendMoreRequests() bool {
	date := time.Now().Format("2006-01-02")
	count, _ := c.db.GetActionCount(date)
	return count < c.config.MaxConnectionsPerDay
}

// GetConnectionStats returns statistics about connections
func (c *Connector) GetConnectionStats() map[string]interface{} {
	pending, _ := c.db.GetConnectionsByStatus("pending", 1000)
	accepted, _ := c.db.GetConnectionsByStatus("accepted", 1000)
	rejected, _ := c.db.GetConnectionsByStatus("rejected", 1000)

	return map[string]interface{}{
		"pending":  len(pending),
		"accepted": len(accepted),
		"rejected": len(rejected),
		"total":    len(pending) + len(accepted) + len(rejected),
	}
}
