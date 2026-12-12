package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/thoufeee/common-system/nats"
	"github.com/thoufeee/profile-system/models"
	"github.com/thoufeee/profile-system/repository"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// handler model
type NATSHandler struct {
	DB     *gorm.DB
	Logger *slog.Logger
}

// for new handlers
func NewNATSHandler(db *gorm.DB, logger *slog.Logger) *NATSHandler {
	return &NATSHandler{
		DB:     db,
		Logger: logger,
	}
}

// handler for  events
func (h *NATSHandler) HandleEvent(
	ctx context.Context,
	event nats.Event,
) error {
	h.Logger.Info(
		"received NATS event",
		"event_id", event.ID,
		"event_type", event.Type,
		"source", event.Source,
	)

	switch event.Type {
	case nats.SubjectUserCreated:
		return h.handleUserCreated(ctx, event)

	case nats.SubjectTrainerRegistered:
		return h.handleTrainerRegistered(ctx, event)

	default:
		h.Logger.Warn(
			"unsupported NATS event",
			"event_id", event.ID,
			"event_type", event.Type,
		)
		return fmt.Errorf("unsupported event type: %s", event.Type)
	}
}

// handler for when user creation
func (h *NATSHandler) handleUserCreated(
	ctx context.Context,
	event nats.Event,
) error {
	var payload nats.UserCreatedPayload

	// Decode event payload
	payloadBytes, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("marshal user payload: %w", err)
	}

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return fmt.Errorf("decode user payload: %w", err)
	}

	// Validate user ID
	userID, err := uuid.Parse(payload.UserID)
	if err != nil {
		return fmt.Errorf("invalid user ID: %w", err)
	}

	// Use the transaction provided by ProcessOnce
	db := repository.DBFromContext(ctx, h.DB)

	profile := models.UserProfile{
		UserID:       userID,
		Name:         payload.Name,
		Age:          payload.Age,
		Phone:        payload.Phone,
		ProfileImage: payload.ProfileImage,
	}

	// Avoid duplicate profile creation
	result := db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}},
			DoNothing: true,
		}).
		Create(&profile)

	if result.Error != nil {
		h.Logger.Error(
			"failed to create user profile",
			"event_id", event.ID,
			"user_id", payload.UserID,
			"error", result.Error,
		)
		return fmt.Errorf("create user profile: %w", result.Error)
	}

	h.Logger.Info(
		"user profile processed successfully",
		"event_id", event.ID,
		"user_id", payload.UserID,
		"created", result.RowsAffected > 0,
	)

	return nil
}

// handler for trainer creation
func (h *NATSHandler) handleTrainerRegistered(
	ctx context.Context,
	event nats.Event,
) error {
	var payload nats.TrainerRegisteredPayload

	// Decode event payload
	payloadBytes, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("marshal trainer payload: %w", err)
	}

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return fmt.Errorf("decode trainer payload: %w", err)
	}

	// Validate user ID
	userID, err := uuid.Parse(payload.UserID)
	if err != nil {
		return fmt.Errorf("invalid trainer user ID: %w", err)
	}

	// Use the transaction provided by ProcessOnce
	db := repository.DBFromContext(ctx, h.DB).WithContext(ctx)

	// Create user profile.
	userProfile := models.UserProfile{
		UserID:       userID,
		Name:         payload.Name,
		Age:          payload.Age,
		Phone:        payload.Phone,
		ProfileImage: payload.ProfileImage,
	}

	result := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoNothing: true,
	}).Create(&userProfile)

	if result.Error != nil {
		h.Logger.Error(
			"failed to create trainer user profile",
			"event_id", event.ID,
			"user_id", payload.UserID,
			"error", result.Error,
		)
		return fmt.Errorf("create trainer user profile: %w", result.Error)
	}

	// Create trainer profile
	trainerProfile := models.TrainerProfile{
		UserID:          userID,
		Bio:             payload.Bio,
		Specializations: payload.Specializations,
		ExperienceYears: payload.ExperienceYears,
		Certifications:  payload.Certifications,
		HourlyRate:      payload.HourlyRate,
		ProfileImage:    payload.ProfileImage,
		Status:          "PENDING",
	}

	result = db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoNothing: true,
	}).Create(&trainerProfile)

	if result.Error != nil {
		h.Logger.Error(
			"failed to create trainer profile",
			"event_id", event.ID,
			"user_id", payload.UserID,
			"error", result.Error,
		)
		return fmt.Errorf("create trainer profile: %w", result.Error)
	}

	h.Logger.Info(
		"trainer profile processed successfully",
		"event_id", event.ID,
		"user_id", payload.UserID,
		"user_profile_created", true,
		"trainer_profile_created", result.RowsAffected > 0,
	)

	return nil
}
