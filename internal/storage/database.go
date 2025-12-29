package storage

import (
	"time"

	"github.com/educational/linkedin-simulator/internal/config"
	"github.com/educational/linkedin-simulator/internal/logging"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Profile represents a mock LinkedIn profile
type Profile struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Headline  string    `json:"headline"`
	Location  string    `json:"location"`
	Industry  string    `json:"industry"`
	Company   string    `json:"company"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Connection represents a connection record
type Connection struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ProfileID uint      `json:"profile_id" gorm:"index"`
	Status    string    `json:"status"` // pending, accepted, rejected
	Message   string    `json:"message"`
	SentAt    time.Time `json:"sent_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Message represents a sent message
type Message struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ProfileID uint      `json:"profile_id" gorm:"index"`
	Content   string    `json:"content"`
	Status    string    `json:"status"` // sent, read, archived
	SentAt    time.Time `json:"sent_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ActionLog represents a logged action
type ActionLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Action    string    `json:"action"` // search, connect, message
	Details   string    `json:"details"`
	Status    string    `json:"status"` // success, failed
	CreatedAt time.Time `json:"created_at"`
}

// RateLimit represents rate limiting data
type RateLimit struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Action    string    `json:"action" gorm:"index"`
	Count     int       `json:"count"`
	Date      string    `json:"date" gorm:"index"`
	Hour      int       `json:"hour"`
	CreatedAt time.Time `json:"created_at"`
}

type Database struct {
	db *gorm.DB
}

var dbInstance *Database

// InitDB initializes the database connection
func InitDB(cfg *config.Config) (*Database, error) {
	logging.Info("Initializing database", "path", cfg.Database.Path)

	db, err := gorm.Open(sqlite.Open(cfg.Database.Path), &gorm.Config{})
	if err != nil {
		logging.Error("Failed to connect to database", "error", err)
		return nil, err
	}

	// Auto-migrate tables
	err = db.AutoMigrate(
		&Profile{},
		&Connection{},
		&Message{},
		&ActionLog{},
		&RateLimit{},
	)
	if err != nil {
		logging.Error("Failed to migrate database", "error", err)
		return nil, err
	}

	logging.Info("Database initialized successfully")

	dbInstance = &Database{db: db}
	return dbInstance, nil
}

// GetDB returns the database instance
func GetDB() *Database {
	return dbInstance
}

// GetGormDB returns the GORM database handle
func (d *Database) GetGormDB() *gorm.DB {
	return d.db
}

// SaveProfile saves or updates a profile
func (d *Database) SaveProfile(profile *Profile) error {
	return d.db.Save(profile).Error
}

// GetProfile retrieves a profile by ID
func (d *Database) GetProfile(id uint) (*Profile, error) {
	var profile Profile
	if err := d.db.First(&profile, id).Error; err != nil {
		return nil, err
	}
	return &profile, nil
}

// GetAllProfiles retrieves all profiles
func (d *Database) GetAllProfiles(limit int) ([]Profile, error) {
	var profiles []Profile
	if err := d.db.Limit(limit).Find(&profiles).Error; err != nil {
		return nil, err
	}
	return profiles, nil
}

// SaveConnection saves a connection record
func (d *Database) SaveConnection(conn *Connection) error {
	return d.db.Save(conn).Error
}

// GetConnectionsByStatus retrieves connections by status
func (d *Database) GetConnectionsByStatus(status string, limit int) ([]Connection, error) {
	var conns []Connection
	if err := d.db.Where("status = ?", status).Limit(limit).Find(&conns).Error; err != nil {
		return nil, err
	}
	return conns, nil
}

// SaveMessage saves a message record
func (d *Database) SaveMessage(msg *Message) error {
	return d.db.Save(msg).Error
}

// LogAction logs an action
func (d *Database) LogAction(action, details, status string) error {
	log := &ActionLog{
		Action:    action,
		Details:   details,
		Status:    status,
		CreatedAt: time.Now(),
	}
	return d.db.Create(log).Error
}

// GetActionCount returns the count of actions for a given day
func (d *Database) GetActionCount(date string) (int, error) {
	var count int64
	if err := d.db.Model(&ActionLog{}).
		Where("DATE(created_at) = ?", date).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return int(count), nil
}

// IncrementRateLimit increments the rate limit counter
func (d *Database) IncrementRateLimit(action, date string, hour int) error {
	var rl RateLimit
	result := d.db.Where("action = ? AND date = ? AND hour = ?", action, date, hour).First(&rl)

	if result.RowsAffected == 0 {
		// Create new rate limit record
		rl = RateLimit{
			Action:    action,
			Count:     1,
			Date:      date,
			Hour:      hour,
			CreatedAt: time.Now(),
		}
		return d.db.Create(&rl).Error
	}

	// Update existing record
	rl.Count++
	return d.db.Save(&rl).Error
}

// GetRateLimitCount returns the rate limit count
func (d *Database) GetRateLimitCount(action, date string, hour int) (int, error) {
	var rl RateLimit
	result := d.db.Where("action = ? AND date = ? AND hour = ?", action, date, hour).First(&rl)

	if result.RowsAffected == 0 {
		return 0, nil
	}
	return rl.Count, nil
}

// Close closes the database connection
func (d *Database) Close() error {
	sqlDB, err := d.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
