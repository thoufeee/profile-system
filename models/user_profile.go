package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// user profile

type UserProfile struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	// Reference to Auth Service user ID
	UserID uuid.UUID `gorm:"type:uuid;uniqueIndex;not null" json:"user_id"`

	Name         string `gorm:"not null" json:"name"`
	Age          int    `json:"age"`
	Phone        string `json:"phone"`
	ProfileImage string `json:"profile_image"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
