package config

import (
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Config holds all configuration for the application
type Config struct {
	App       AppConfig       `mapstructure:"app"`
	Logging   LoggingConfig   `mapstructure:"logging"`
	Database  DatabaseConfig  `mapstructure:"database"`
	Auth      AuthConfig      `mapstructure:"auth"`
	Search    SearchConfig    `mapstructure:"search"`
	Connect   ConnectConfig   `mapstructure:"connect"`
	Message   MessageConfig   `mapstructure:"message"`
	Stealth   StealthConfig   `mapstructure:"stealth"`
	Actions   ActionsConfig   `mapstructure:"actions"`
	Reporting ReportingConfig `mapstructure:"reporting"`
}

type AppConfig struct {
	Name        string `mapstructure:"name"`
	Version     string `mapstructure:"version"`
	Mode        string `mapstructure:"mode"`
	Description string `mapstructure:"description"`
}

type LoggingConfig struct {
	Level        string `mapstructure:"level"`
	Format       string `mapstructure:"format"`
	Output       string `mapstructure:"output"`
	MaxLogSizeMB int    `mapstructure:"max_log_size_mb"`
	MaxBackups   int    `mapstructure:"max_backups"`
}

type DatabaseConfig struct {
	Driver                 string `mapstructure:"driver"`
	Path                   string `mapstructure:"path"`
	MaxOpenConns           int    `mapstructure:"max_open_conns"`
	MaxIdleConns           int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetimeSeconds int    `mapstructure:"conn_max_lifetime_seconds"`
}

type AuthConfig struct {
	Username          string `mapstructure:"username"`
	Password          string `mapstructure:"password"`
	SessionTimeoutMin int    `mapstructure:"session_timeout_minutes"`
	MockUserAgent     string `mapstructure:"mock_user_agent"`
}

type SearchConfig struct {
	Keywords         []string `mapstructure:"keywords"`
	ResultsPerSearch int      `mapstructure:"results_per_search"`
	MockDataFile     string   `mapstructure:"mock_data_file"`
}

type ConnectConfig struct {
	MaxConnectionsPerDay         int    `mapstructure:"max_connections_per_day"`
	MaxConnectionRequestsPerHour int    `mapstructure:"max_connection_requests_per_hour"`
	CooldownMinMs                int    `mapstructure:"cooldown_min_ms"`
	CooldownMaxMs                int    `mapstructure:"cooldown_max_ms"`
	DefaultMessage               string `mapstructure:"default_message"`
	PersonalizedMessagesEnabled  bool   `mapstructure:"personalized_messages_enabled"`
}

type MessageConfig struct {
	Templates         map[string]string `mapstructure:"templates"`
	TypingSpeedWPM    int               `mapstructure:"typing_speed_wpm"`
	TypoChancePercent int               `mapstructure:"typo_chance_percent"`
	MessageDelayMinMs int               `mapstructure:"message_delay_min_ms"`
	MessageDelayMaxMs int               `mapstructure:"message_delay_max_ms"`
}

type StealthConfig struct {
	MouseEnabled             bool   `mapstructure:"mouse_enabled"`
	MouseDurationMs          int    `mapstructure:"mouse_duration_ms"`
	RandomPauseMinMs         int    `mapstructure:"random_pause_min_ms"`
	RandomPauseMaxMs         int    `mapstructure:"random_pause_max_ms"`
	ScrollEnabled            bool   `mapstructure:"scroll_enabled"`
	ScrollItemsPerAction     int    `mapstructure:"scroll_items_per_action"`
	BusinessHoursEnabled     bool   `mapstructure:"business_hours_enabled"`
	BusinessHoursStart       string `mapstructure:"business_hours_start"`
	BusinessHoursEnd         string `mapstructure:"business_hours_end"`
	Timezone                 string `mapstructure:"timezone"`
	UserAgentRotationEnabled bool   `mapstructure:"user_agent_rotation_enabled"`
}

type ActionsConfig struct {
	MaxActionsPerDay int      `mapstructure:"max_actions_per_day"`
	EnabledActions   []string `mapstructure:"enabled_actions"`
	RandomizeOrder   bool     `mapstructure:"randomize_order"`
}

type ReportingConfig struct {
	Enabled           bool   `mapstructure:"enabled"`
	ExportFormat      string `mapstructure:"export_format"`
	ExportPath        string `mapstructure:"export_path"`
	IncludeStatistics bool   `mapstructure:"include_statistics"`
	IncludeTimestamps bool   `mapstructure:"include_timestamps"`
}

var cfg *Config

// Load loads configuration from config file and environment variables
func Load(configPath string) (*Config, error) {
	v := viper.New()

	// Set default values
	setDefaults(v)

	// Load config file if provided
	if configPath != "" {
		v.SetConfigFile(configPath)
		if err := v.ReadInConfig(); err != nil {
			return nil, err
		}
	} else {
		// Try to load from default locations
		v.AddConfigPath("./config")
		v.AddConfigPath(".")
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		_ = v.ReadInConfig() // Ignore error, use defaults if not found
	}

	// Load environment variables with APP_ prefix
	v.SetEnvPrefix("APP")
	v.AutomaticEnv()

	// Unmarshal into struct
	cfg = &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Get returns the current configuration
func Get() *Config {
	if cfg == nil {
		Load("")
	}
	return cfg
}

// setDefaults sets default values
func setDefaults(v *viper.Viper) {
	v.SetDefault("app.name", "linkedin-simulator")
	v.SetDefault("app.version", "1.0.0")
	v.SetDefault("app.mode", "development")
	v.SetDefault("logging.level", "info")
	v.SetDefault("logging.format", "json")
	v.SetDefault("logging.output", "stdout")
	v.SetDefault("database.driver", "sqlite")
	v.SetDefault("database.path", "./data/simulator.db")
	v.SetDefault("database.max_open_conns", 5)
	v.SetDefault("database.max_idle_conns", 2)
	v.SetDefault("connect.max_connections_per_day", 50)
	v.SetDefault("connect.max_connection_requests_per_hour", 10)
	v.SetDefault("connect.cooldown_min_ms", 1000)
	v.SetDefault("connect.cooldown_max_ms", 5000)
	v.SetDefault("stealth.mouse_enabled", true)
	v.SetDefault("stealth.business_hours_enabled", true)
}

// EnsureDataDirectories creates necessary data directories
func EnsureDataDirectories() error {
	dirs := []string{
		"./data",
		"./data/mock-profiles",
		"./reports",
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return nil
}

// GetConfigPath returns the full path to config file
func GetConfigPath() string {
	return filepath.Join("config", "config.yaml")
}
