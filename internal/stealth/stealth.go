package stealth

import (
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/educational/linkedin-simulator/internal/config"
	"github.com/educational/linkedin-simulator/internal/logging"
)

// Point represents a 2D point
type Point struct {
	X float64
	Y float64
}

// MouseMovement represents simulated mouse movement
type MouseMovement struct {
	StartPoint Point
	EndPoint   Point
	Duration   time.Duration
	Path       []Point
}

// StealthBehavior handles human-like behavior simulation
type StealthBehavior struct {
	config *config.StealthConfig
}

// NewStealthBehavior creates a new stealth behavior instance
func NewStealthBehavior(cfg *config.StealthConfig) *StealthBehavior {
	return &StealthBehavior{
		config: cfg,
	}
}

// SimulateMouseMovement simulates mouse movement using Bezier curves
// This is purely mathematical - no actual mouse control
func (s *StealthBehavior) SimulateMouseMovement(startX, startY, endX, endY float64) MouseMovement {
	movement := MouseMovement{
		StartPoint: Point{startX, startY},
		EndPoint:   Point{endX, endY},
		Duration:   time.Duration(s.config.MouseDurationMs) * time.Millisecond,
	}

	// Generate Bezier curve path
	movement.Path = s.generateBezierCurve(movement.StartPoint, movement.EndPoint, 20)

	logging.Debug("Mouse movement simulated",
		"start_x", startX, "start_y", startY,
		"end_x", endX, "end_y", endY,
		"path_points", len(movement.Path))

	return movement
}

// generateBezierCurve generates a Bezier curve between two points
func (s *StealthBehavior) generateBezierCurve(start, end Point, numPoints int) []Point {
	// Control point (adds natural curve)
	controlX := (start.X+end.X)/2.0 + (rand.Float64()-0.5)*100
	controlY := (start.Y+end.Y)/2.0 + (rand.Float64()-0.5)*100
	control := Point{controlX, controlY}

	points := make([]Point, numPoints)
	for i := 0; i < numPoints; i++ {
		t := float64(i) / float64(numPoints-1)
		// Quadratic Bezier curve formula
		x := (1-t)*(1-t)*start.X + 2*(1-t)*t*control.X + t*t*end.X
		y := (1-t)*(1-t)*start.Y + 2*(1-t)*t*control.Y + t*t*end.Y
		points[i] = Point{x, y}
	}

	return points
}

// RandomPause applies a random pause to simulate human thinking
func (s *StealthBehavior) RandomPause() time.Duration {
	minMs := s.config.RandomPauseMinMs
	maxMs := s.config.RandomPauseMaxMs
	delayMs := rand.Intn(maxMs-minMs) + minMs
	delay := time.Duration(delayMs) * time.Millisecond

	time.Sleep(delay)
	logging.Debug("Random pause applied", "delay_ms", delayMs)
	return delay
}

// SimulateScrolling simulates scrolling behavior
func (s *StealthBehavior) SimulateScrolling(itemsToScroll int) {
	if !s.config.ScrollEnabled {
		return
	}

	actualItems := itemsToScroll
	if actualItems > s.config.ScrollItemsPerAction {
		actualItems = s.config.ScrollItemsPerAction
	}

	for i := 0; i < actualItems; i++ {
		// Random scroll duration
		scrollTime := time.Duration(rand.Intn(1000)+200) * time.Millisecond
		time.Sleep(scrollTime)

		// Random pause between scrolls
		s.RandomPause()
	}

	logging.Debug("Scrolling simulated", "items", actualItems)
}

// SimulateHovering simulates hovering over elements
func (s *StealthBehavior) SimulateHovering(duration time.Duration) {
	baseTime := duration.Milliseconds()
	// Add random variation (+/- 20%)
	variance := int64(float64(baseTime) * 0.2)
	actualTime := baseTime + int64(rand.Intn(int(variance*2))) - variance

	time.Sleep(time.Duration(actualTime) * time.Millisecond)
	logging.Debug("Hovering simulated", "duration_ms", actualTime)
}

// IsBusinessHours checks if current time is within business hours
func (s *StealthBehavior) IsBusinessHours() bool {
	if !s.config.BusinessHoursEnabled {
		return true
	}

	now := time.Now()

	// Parse business hours
	startParts := parseTimeString(s.config.BusinessHoursStart)
	endParts := parseTimeString(s.config.BusinessHoursEnd)

	currentHour := now.Hour()
	currentMin := now.Minute()

	startTime := startParts[0]*60 + startParts[1]
	endTime := endParts[0]*60 + endParts[1]
	currentTime := currentHour*60 + currentMin

	isWithinHours := currentTime >= startTime && currentTime <= endTime
	logging.Debug("Business hours check",
		"is_within", isWithinHours,
		"current_time", fmt.Sprintf("%02d:%02d", currentHour, currentMin))

	return isWithinHours
}

// parseTimeString parses time string like "09:00"
func parseTimeString(timeStr string) [2]int {
	var result [2]int
	fmt.Sscanf(timeStr, "%d:%d", &result[0], &result[1])
	return result
}

// SimulateTypingRhythm simulates human typing rhythm with pauses and corrections
func (s *StealthBehavior) SimulateTypingRhythm(textLength int) time.Duration {
	totalTime := 0

	// Vary typing speed (simulate thinking and corrections)
	for i := 0; i < textLength; i++ {
		// Random character duration (50-150ms per character)
		charTime := rand.Intn(100) + 50
		totalTime += charTime

		// Occasional typos and corrections
		if rand.Float64() < 0.02 { // 2% chance of typo
			totalTime += 300 + rand.Intn(500) // Time to notice and correct
		}

		// Random thinking pause every 5-10 characters
		if i%rand.Intn(5)+5 == 0 {
			totalTime += rand.Intn(500) + 100
		}
	}

	duration := time.Duration(totalTime) * time.Millisecond
	time.Sleep(duration)
	logging.Debug("Typing rhythm simulated", "duration_ms", totalTime, "text_length", textLength)
	return duration
}

// GetRandomUserAgent returns a random user agent
func (s *StealthBehavior) GetRandomUserAgent() string {
	userAgents := []string{
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/14.1.1 Safari/605.1.15",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:89.0) Gecko/20100101 Firefox/89.0",
	}
	return userAgents[rand.Intn(len(userAgents))]
}

// CalculateJitter adds random jitter to coordinates
func (s *StealthBehavior) CalculateJitter(baseValue float64, jitterPercent float64) float64 {
	jitterAmount := baseValue * (jitterPercent / 100.0)
	return baseValue + (rand.Float64()-0.5)*2*jitterAmount
}

// SimulateActivityPattern simulates realistic activity patterns
func (s *StealthBehavior) SimulateActivityPattern() map[string]interface{} {
	return map[string]interface{}{
		"business_hours_enabled": s.config.BusinessHoursEnabled,
		"business_hours_start":   s.config.BusinessHoursStart,
		"business_hours_end":     s.config.BusinessHoursEnd,
		"mouse_movement_enabled": s.config.MouseEnabled,
		"scroll_enabled":         s.config.ScrollEnabled,
		"user_agent_rotation":    s.config.UserAgentRotationEnabled,
		"random_pause_range":     fmt.Sprintf("%d-%d ms", s.config.RandomPauseMinMs, s.config.RandomPauseMaxMs),
	}
}

// DistanceBetweenPoints calculates Euclidean distance between two points
func DistanceBetweenPoints(p1, p2 Point) float64 {
	dx := p2.X - p1.X
	dy := p2.Y - p1.Y
	return math.Sqrt(dx*dx + dy*dy)
}

// PathLength calculates total path length
func PathLength(path []Point) float64 {
	if len(path) < 2 {
		return 0
	}

	length := 0.0
	for i := 0; i < len(path)-1; i++ {
		length += DistanceBetweenPoints(path[i], path[i+1])
	}
	return length
}
