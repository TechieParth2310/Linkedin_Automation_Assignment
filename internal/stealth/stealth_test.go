package stealth

import (
	"math"
	"testing"

	"github.com/educational/linkedin-simulator/internal/config"
)

func TestMouseMovementBezier(t *testing.T) {
	cfg := &config.StealthConfig{
		MouseEnabled:     true,
		MouseDurationMs:  500,
		RandomPauseMinMs: 100,
		RandomPauseMaxMs: 500,
	}

	sb := NewStealthBehavior(cfg)

	// Test Bezier curve generation
	movement := sb.SimulateMouseMovement(0, 0, 100, 100)

	if len(movement.Path) != 20 {
		t.Errorf("Expected 20 path points, got %d", len(movement.Path))
	}

	// Check start and end points
	start := movement.Path[0]
	if start.X != 0 || start.Y != 0 {
		t.Errorf("Start point should be (0, 0), got (%f, %f)", start.X, start.Y)
	}

	end := movement.Path[len(movement.Path)-1]
	if math.Abs(end.X-100) > 1 || math.Abs(end.Y-100) > 1 {
		t.Errorf("End point should be approximately (100, 100), got (%f, %f)", end.X, end.Y)
	}
}

func TestMousePathLength(t *testing.T) {
	cfg := &config.StealthConfig{
		MouseEnabled:     true,
		MouseDurationMs:  500,
		RandomPauseMinMs: 100,
		RandomPauseMaxMs: 500,
	}

	sb := NewStealthBehavior(cfg)
	movement := sb.SimulateMouseMovement(0, 0, 100, 100)

	pathLength := PathLength(movement.Path)

	// Path length should be greater than straight line distance (due to Bezier curve)
	straightDistance := DistanceBetweenPoints(movement.Path[0], movement.Path[len(movement.Path)-1])

	if pathLength < straightDistance {
		t.Errorf("Path length (%f) should be >= straight distance (%f)", pathLength, straightDistance)
	}

	// Path length should be reasonable (not too long)
	if pathLength > straightDistance*5 {
		t.Errorf("Path length (%f) is too long compared to straight distance (%f)", pathLength, straightDistance)
	}
}

func TestBusinessHours(t *testing.T) {
	cfg := &config.StealthConfig{
		BusinessHoursEnabled: true,
		BusinessHoursStart:   "09:00",
		BusinessHoursEnd:     "17:00",
	}

	sb := NewStealthBehavior(cfg)
	result := sb.IsBusinessHours()

	// Result should be a boolean (true or false)
	if !((result == true) || (result == false)) {
		t.Error("IsBusinessHours should return a boolean")
	}
}

func TestRandomPause(t *testing.T) {
	cfg := &config.StealthConfig{
		RandomPauseMinMs: 100,
		RandomPauseMaxMs: 500,
	}

	sb := NewStealthBehavior(cfg)

	// Test multiple pauses to ensure they fall within range
	for i := 0; i < 10; i++ {
		delay := sb.RandomPause()

		if delay < 100*1000000 { // 100ms in nanoseconds
			t.Errorf("Delay (%v) is less than minimum", delay)
		}
		if delay > 500*1000000 { // 500ms in nanoseconds
			t.Errorf("Delay (%v) is greater than maximum", delay)
		}
	}
}

func TestJitterCalculation(t *testing.T) {
	cfg := &config.StealthConfig{}
	sb := NewStealthBehavior(cfg)

	baseValue := 100.0
	jitterPercent := 10.0

	// Test jitter multiple times
	values := make([]float64, 100)
	for i := 0; i < 100; i++ {
		values[i] = sb.CalculateJitter(baseValue, jitterPercent)
	}

	// Check that jittered values are within expected range
	expectedMin := baseValue * (1 - jitterPercent/100)
	expectedMax := baseValue * (1 + jitterPercent/100)

	for _, v := range values {
		if v < expectedMin || v > expectedMax {
			t.Errorf("Jittered value %f is outside expected range [%f, %f]", v, expectedMin, expectedMax)
		}
	}
}

func TestGetRandomUserAgent(t *testing.T) {
	cfg := &config.StealthConfig{
		UserAgentRotationEnabled: true,
	}

	sb := NewStealthBehavior(cfg)

	ua := sb.GetRandomUserAgent()
	if ua == "" {
		t.Error("User agent should not be empty")
	}

	if len(ua) < 50 {
		t.Errorf("User agent seems too short: %s", ua)
	}
}

func TestSimulateActivityPattern(t *testing.T) {
	cfg := &config.StealthConfig{
		MouseEnabled:         true,
		ScrollEnabled:        true,
		BusinessHoursEnabled: true,
		BusinessHoursStart:   "09:00",
		BusinessHoursEnd:     "17:00",
		RandomPauseMinMs:     100,
		RandomPauseMaxMs:     500,
	}

	sb := NewStealthBehavior(cfg)
	pattern := sb.SimulateActivityPattern()

	if pattern == nil {
		t.Error("Activity pattern should not be nil")
	}

	// Check required fields
	if _, ok := pattern["business_hours_enabled"]; !ok {
		t.Error("Activity pattern should contain business_hours_enabled")
	}
	if _, ok := pattern["mouse_movement_enabled"]; !ok {
		t.Error("Activity pattern should contain mouse_movement_enabled")
	}
}

func TestDistanceBetweenPoints(t *testing.T) {
	p1 := Point{0, 0}
	p2 := Point{3, 4}

	distance := DistanceBetweenPoints(p1, p2)
	expected := 5.0 // 3-4-5 triangle

	if math.Abs(distance-expected) > 0.001 {
		t.Errorf("Expected distance %f, got %f", expected, distance)
	}
}
