package dto

import (
	"time"

	"github.com/google/uuid"
)

type UpdateUserProfileRequest struct {
	Name         *string `json:"name" binding:"omitempty,min=2,max=100"`
	Age          *int    `json:"age" binding:"omitempty,gte=1,lte=120"`
	Phone        *string `json:"phone" binding:"omitempty,min=10,max=15"`
	ProfileImage *string `json:"profile_image" binding:"omitempty,url"`
}

type UserProfileResponse struct {
	ID           uuid.UUID `json:"id"`
	UserID       uuid.UUID `json:"user_id"`
	Name         string    `json:"name"`
	Age          int       `json:"age"`
	Phone        string    `json:"phone"`
	ProfileImage string    `json:"profile_image"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
