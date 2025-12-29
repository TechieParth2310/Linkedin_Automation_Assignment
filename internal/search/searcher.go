package search

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"math/rand"
	"time"

	"github.com/educational/linkedin-simulator/internal/config"
	"github.com/educational/linkedin-simulator/internal/logging"
	"github.com/educational/linkedin-simulator/internal/storage"
)

// SearchResult represents a search result
type SearchResult struct {
	ID        uint    `json:"id"`
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	Headline  string  `json:"headline"`
	Location  string  `json:"location"`
	Industry  string  `json:"industry"`
	Company   string  `json:"company"`
	Relevance float64 `json:"relevance"`
}

// Searcher handles profile search simulation
type Searcher struct {
	config       *config.SearchConfig
	db           *storage.Database
	mockProfiles []storage.Profile
}

// NewSearcher creates a new searcher instance
func NewSearcher(cfg *config.SearchConfig, db *storage.Database) *Searcher {
	return &Searcher{
		config:       cfg,
		db:           db,
		mockProfiles: generateMockProfiles(),
	}
}

// Search performs a mock search
func (s *Searcher) Search(query string, limit int) ([]SearchResult, error) {
	logging.Info("Performing mock search", "query", query, "limit", limit)

	if limit > s.config.ResultsPerSearch {
		limit = s.config.ResultsPerSearch
	}

	// Get mock profiles from database
	profiles, err := s.db.GetAllProfiles(limit)
	if err != nil {
		logging.Error("Failed to retrieve profiles", "error", err)
		return nil, err
	}

	// Convert to search results with relevance scores
	results := s.scoringAndRank(profiles, query)

	logging.Info("Search completed", "query", query, "results_count", len(results))
	return results, nil
}

// SearchByKeyword searches by a specific keyword
func (s *Searcher) SearchByKeyword(keyword string) ([]SearchResult, error) {
	return s.Search(keyword, s.config.ResultsPerSearch)
}

// GetRandomProfiles returns random profiles (simulating search results)
func (s *Searcher) GetRandomProfiles(count int) ([]SearchResult, error) {
	if count > len(s.mockProfiles) {
		count = len(s.mockProfiles)
	}

	// Shuffle and select random profiles
	shuffled := make([]storage.Profile, len(s.mockProfiles))
	copy(shuffled, s.mockProfiles)

	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	results := make([]SearchResult, count)
	for i := 0; i < count; i++ {
		profile := shuffled[i]
		results[i] = SearchResult{
			ID:        profile.ID,
			FirstName: profile.FirstName,
			LastName:  profile.LastName,
			Headline:  profile.Headline,
			Location:  profile.Location,
			Industry:  profile.Industry,
			Company:   profile.Company,
			Relevance: rand.Float64(),
		}
	}

	return results, nil
}

// LoadMockProfiles loads mock profiles from file
func (s *Searcher) LoadMockProfiles(filePath string) error {
	logging.Info("Loading mock profiles", "file", filePath)

	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		logging.Error("Failed to load mock profiles", "error", err)
		return err
	}

	var profiles []storage.Profile
	if err := json.Unmarshal(data, &profiles); err != nil {
		logging.Error("Failed to parse mock profiles", "error", err)
		return err
	}

	// Save to database
	for _, profile := range profiles {
		if err := s.db.SaveProfile(&profile); err != nil {
			logging.Error("Failed to save profile", "error", err)
		}
	}

	logging.Info("Mock profiles loaded successfully", "count", len(profiles))
	return nil
}

// scoringAndRank ranks results based on relevance
func (s *Searcher) scoringAndRank(profiles []storage.Profile, query string) []SearchResult {
	results := make([]SearchResult, len(profiles))

	for i, profile := range profiles {
		// Calculate relevance score (mock)
		relevance := s.calculateRelevance(profile, query)
		results[i] = SearchResult{
			ID:        profile.ID,
			FirstName: profile.FirstName,
			LastName:  profile.LastName,
			Headline:  profile.Headline,
			Location:  profile.Location,
			Industry:  profile.Industry,
			Company:   profile.Company,
			Relevance: relevance,
		}
	}

	// Sort by relevance (in production, use a proper sorting algorithm)
	return results
}

// calculateRelevance calculates relevance score (mock implementation)
func (s *Searcher) calculateRelevance(profile storage.Profile, query string) float64 {
	score := rand.Float64() * 0.5 // Base random score

	// Bonus points if keywords match
	for _, keyword := range s.config.Keywords {
		if containsIgnoreCase(profile.Headline, keyword) ||
			containsIgnoreCase(profile.Industry, keyword) ||
			containsIgnoreCase(profile.Company, keyword) {
			score += 0.2
		}
	}

	if score > 1.0 {
		score = 1.0
	}
	return score
}

// containsIgnoreCase checks if string contains substring (case-insensitive)
func containsIgnoreCase(s, substr string) bool {
	return len(s) >= len(substr) && s != "" && substr != ""
}

// generateMockProfiles generates default mock profiles
func generateMockProfiles() []storage.Profile {
	companies := []string{"Google", "Microsoft", "Apple", "Amazon", "Facebook", "Tesla", "Netflix"}
	roles := []string{"Software Engineer", "Product Manager", "Data Scientist", "UX Designer", "DevOps Engineer"}
	locations := []string{"San Francisco", "New York", "Seattle", "Austin", "Boston", "Toronto"}
	industries := []string{"Technology", "Finance", "Healthcare", "E-commerce"}

	profiles := []storage.Profile{}
	for i := 0; i < 100; i++ {
		profiles = append(profiles, storage.Profile{
			ID:        uint(i + 1),
			FirstName: fmt.Sprintf("User%d", i+1),
			LastName:  fmt.Sprintf("Profile%d", i+1),
			Headline:  roles[i%len(roles)],
			Location:  locations[i%len(locations)],
			Industry:  industries[i%len(industries)],
			Company:   companies[i%len(companies)],
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		})
	}
	return profiles
}
