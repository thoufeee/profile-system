package models

import "time"

// model for tracking processed event ID
type ProcessedEvent struct {
	ID          uint      `gorm:"primaryKey"`
	EventID     string    `gorm:"uniqueIndex;not null"`
	ProcessedAt time.Time `gorm:"not null"`
}
