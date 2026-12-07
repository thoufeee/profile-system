package dto

import (
	"time"

	"github.com/google/uuid"
)

type UpdateTrainerProfileRequest struct {
	Bio             *string   `json:"bio" binding:"omitempty,max=2000"`
	Specializations *[]string `json:"specializations" binding:"omitempty,dive,required"`
	ExperienceYears *int      `json:"experience_years" binding:"omitempty,gte=0,lte=60"`
	Certifications  *[]string `json:"certifications" binding:"omitempty,dive,required"`
	HourlyRate      *float64  `json:"hourly_rate" binding:"omitempty,gt=0"`
	ProfileImage    *string   `json:"profile_image" binding:"omitempty,url"`
}

type TrainerProfileResponse struct {
	ID              uuid.UUID `json:"id"`
	UserID          uuid.UUID `json:"user_id"`
	Bio             string    `json:"bio"`
	Specializations []string  `json:"specializations"`
	ExperienceYears int       `json:"experience_years"`
	Certifications  []string  `json:"certifications"`
	HourlyRate      float64   `json:"hourly_rate"`
	ProfileImage    string    `json:"profile_image"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
