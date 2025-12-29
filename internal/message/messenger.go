package message

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/educational/linkedin-simulator/internal/config"
	"github.com/educational/linkedin-simulator/internal/logging"
	"github.com/educational/linkedin-simulator/internal/storage"
)

// MessageTemplate represents a message template
type MessageTemplate struct {
	Name      string
	Content   string
	Variables []string
}

// Messenger handles message simulation
type Messenger struct {
	config    *config.MessageConfig
	db        *storage.Database
	templates map[string]MessageTemplate
}

// NewMessenger creates a new messenger instance
func NewMessenger(cfg *config.MessageConfig, db *storage.Database) *Messenger {
	m := &Messenger{
		config:    cfg,
		db:        db,
		templates: make(map[string]MessageTemplate),
	}
	m.initializeTemplates()
	return m
}

// initializeTemplates initializes message templates from config
func (m *Messenger) initializeTemplates() {
	for name, content := range m.config.Templates {
		variables := extractVariables(content)
		m.templates[name] = MessageTemplate{
			Name:      name,
			Content:   content,
			Variables: variables,
		}
	}
}

// SendMessage sends a mock message
func (m *Messenger) SendMessage(profileID uint, content string) error {
	logging.Info("Sending message", "profile_id", profileID)

	// Check rate limits
	now := time.Now()
	date := now.Format("2006-01-02")
	hour := now.Hour()

	hourCount, err := m.db.GetRateLimitCount("message", date, hour)
	if err != nil {
		return err
	}

	if hourCount > 20 { // Max 20 messages per hour
		return fmt.Errorf("message rate limit exceeded")
	}

	// Simulate typing time
	m.simulateTyping(content)

	// Save message to database
	msg := &storage.Message{
		ProfileID: profileID,
		Content:   content,
		Status:    "sent",
		SentAt:    time.Now(),
	}

	if err := m.db.SaveMessage(msg); err != nil {
		logging.Error("Failed to save message", "error", err)
		return err
	}

	// Increment rate limit
	_ = m.db.IncrementRateLimit("message", date, hour)
	_ = m.db.LogAction("message", fmt.Sprintf("profile_id: %d, content_length: %d", profileID, len(content)), "success")

	logging.Info("Message sent successfully", "profile_id", profileID, "content_length", len(content))

	// Wait between messages
	m.waitBetweenMessages()

	return nil
}

// SendTemplateMessage sends a message using a template
func (m *Messenger) SendTemplateMessage(profileID uint, templateName string, variables map[string]string) error {
	template, exists := m.templates[templateName]
	if !exists {
		return fmt.Errorf("template not found: %s", templateName)
	}

	// Interpolate variables
	content := template.Content
	for key, value := range variables {
		placeholder := "{" + key + "}"
		content = strings.ReplaceAll(content, placeholder, value)
	}

	return m.SendMessage(profileID, content)
}

// simulateTyping simulates the typing process
func (m *Messenger) simulateTyping(content string) {
	wordCount := len(strings.Fields(content))
	typingSpeed := m.config.TypingSpeedWPM
	baseTimeMs := (wordCount * 60000) / typingSpeed

	// Add random typos and corrections
	if rand.Intn(100) < m.config.TypoChancePercent {
		// Simulate typo correction delay
		baseTimeMs += 500 + rand.Intn(1000)
		logging.Debug("Simulated typo correction")
	}

	duration := time.Duration(baseTimeMs) * time.Millisecond
	time.Sleep(duration)
	logging.Debug("Typing simulated", "duration_ms", baseTimeMs, "word_count", wordCount)
}

// waitBetweenMessages applies delay between messages
func (m *Messenger) waitBetweenMessages() {
	minMs := m.config.MessageDelayMinMs
	maxMs := m.config.MessageDelayMaxMs
	delay := time.Duration(rand.Intn(maxMs-minMs)+minMs) * time.Millisecond
	time.Sleep(delay)
	logging.Debug("Message delay applied", "delay_ms", delay.Milliseconds())
}

// GetTemplate returns a template by name
func (m *Messenger) GetTemplate(name string) (MessageTemplate, error) {
	template, exists := m.templates[name]
	if !exists {
		return MessageTemplate{}, fmt.Errorf("template not found: %s", name)
	}
	return template, nil
}

// ListTemplates returns all available templates
func (m *Messenger) ListTemplates() []MessageTemplate {
	templates := make([]MessageTemplate, 0, len(m.templates))
	for _, t := range m.templates {
		templates = append(templates, t)
	}
	return templates
}

// extractVariables extracts variables from template
func extractVariables(content string) []string {
	var variables []string
	start := 0
	for {
		start = strings.Index(content[start:], "{")
		if start == -1 {
			break
		}
		end := strings.Index(content[start:], "}")
		if end == -1 {
			break
		}
		variable := content[start+1 : start+end]
		variables = append(variables, variable)
		start = start + end + 1
	}
	return variables
}

// GeneratePersonalizedMessage generates a personalized message
func (m *Messenger) GeneratePersonalizedMessage(firstName, lastName, headline, company string) string {
	templates := []string{
		fmt.Sprintf("Hi %s, I noticed your impressive background in %s. Would love to connect!", firstName, headline),
		fmt.Sprintf("Hi %s, Your work at %s aligns with my interests. Let's connect!", firstName, company),
		fmt.Sprintf("Hi %s, I see we have similar interests in the %s space. Happy to connect!", firstName, headline),
	}

	return templates[rand.Intn(len(templates))]
}

// GetMessageStats returns statistics about sent messages
func (m *Messenger) GetMessageStats() map[string]interface{} {
	return map[string]interface{}{
		"templates_available": len(m.templates),
		"template_names":      getTemplateNames(m.templates),
		"max_hourly_limit":    20,
	}
}

func getTemplateNames(templates map[string]MessageTemplate) []string {
	names := make([]string, 0, len(templates))
	for name := range templates {
		names = append(names, name)
	}
	return names
}
