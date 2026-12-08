package services

import (
	"context"
	"errors"
	"log/slog"

	"github.com/google/uuid"
	"github.com/thoufeee/profile-system/dto"
	"github.com/thoufeee/profile-system/repository"
	"gorm.io/gorm"
)

type TrainerProfileService struct {
	trainerRepo *repository.TrainerProfileRepository
	logger      *slog.Logger
}

func NewTrainerProfileService(
	trainerRepo *repository.TrainerProfileRepository,
	logger *slog.Logger,
) *TrainerProfileService {
	return &TrainerProfileService{
		trainerRepo: trainerRepo,
		logger:      logger,
	}
}

// get trainer profile
func (s *TrainerProfileService) GetTrainerProfile(
	ctx context.Context,
	userID uuid.UUID,
) (*dto.TrainerProfileResponse, error) {
	profile, err := s.trainerRepo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s.logger.Warn("trainer profile not found", "user_id", userID)
			return nil, err
		}

		s.logger.Error("failed to retrieve trainer profile",
			"user_id", userID,
			"error", err,
		)
		return nil, err
	}

	return &dto.TrainerProfileResponse{
		ID:              profile.ID,
		UserID:          profile.UserID,
		Bio:             profile.Bio,
		Specializations: profile.Specializations,
		ExperienceYears: profile.ExperienceYears,
		Certifications:  profile.Certifications,
		HourlyRate:      profile.HourlyRate,
		ProfileImage:    profile.ProfileImage,
		Status:          profile.Status,
		CreatedAt:       profile.CreatedAt,
		UpdatedAt:       profile.UpdatedAt,
	}, nil
}

// update trainer profile
func (s *TrainerProfileService) UpdateTrainerProfile(
	ctx context.Context,
	userID uuid.UUID,
	req dto.UpdateTrainerProfileRequest,
) (*dto.TrainerProfileResponse, error) {
	profile, err := s.trainerRepo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}

		s.logger.Error("failed to retrieve trainer profile for update",
			"user_id", userID,
			"error", err,
		)
		return nil, err
	}

	if req.Bio != nil {
		profile.Bio = *req.Bio
	}

	if req.Specializations != nil {
		profile.Specializations = *req.Specializations
	}

	if req.ExperienceYears != nil {
		profile.ExperienceYears = *req.ExperienceYears
	}

	if req.Certifications != nil {
		profile.Certifications = *req.Certifications
	}

	if req.HourlyRate != nil {
		profile.HourlyRate = *req.HourlyRate
	}

	if req.ProfileImage != nil {
		profile.ProfileImage = *req.ProfileImage
	}

	if err := s.trainerRepo.Update(ctx, profile); err != nil {
		s.logger.Error("failed to update trainer profile",
			"user_id", userID,
			"error", err,
		)
		return nil, err
	}

	s.logger.Info("trainer profile updated successfully", "user_id", userID)

	return s.GetTrainerProfile(ctx, userID)
}
