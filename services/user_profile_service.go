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

type UserProfileService struct {
	userRepo *repository.UserProfileRepository
	logger   *slog.Logger
}

func NewUserProfileService(
	userRepo *repository.UserProfileRepository,
	logger *slog.Logger,
) *UserProfileService {
	return &UserProfileService{
		userRepo: userRepo,
		logger:   logger,
	}
}

// get user profile
func (s *UserProfileService) GetProfile(
	ctx context.Context,
	userID uuid.UUID,
) (*dto.UserProfileResponse, error) {
	profile, err := s.userRepo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s.logger.Warn("user profile not found", "user_id", userID)
			return nil, err
		}

		s.logger.Error("failed to retrieve user profile",
			"user_id", userID,
			"error", err,
		)
		return nil, err
	}

	return &dto.UserProfileResponse{
		ID:           profile.ID,
		UserID:       profile.UserID,
		Name:         profile.Name,
		Age:          profile.Age,
		Phone:        profile.Phone,
		ProfileImage: profile.ProfileImage,
		CreatedAt:    profile.CreatedAt,
		UpdatedAt:    profile.UpdatedAt,
	}, nil
}

// update user profile
func (s *UserProfileService) UpdateProfile(
	ctx context.Context,
	userID uuid.UUID,
	req dto.UpdateUserProfileRequest,
) (*dto.UserProfileResponse, error) {
	profile, err := s.userRepo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}

		s.logger.Error("failed to retrieve user profile for update",
			"user_id", userID,
			"error", err,
		)
		return nil, err
	}

	if req.Name != nil {
		profile.Name = *req.Name
	}

	if req.Age != nil {
		profile.Age = *req.Age
	}

	if req.Phone != nil {
		profile.Phone = *req.Phone
	}

	if req.ProfileImage != nil {
		profile.ProfileImage = *req.ProfileImage
	}

	if err := s.userRepo.Update(ctx, profile); err != nil {
		s.logger.Error("failed to update user profile",
			"user_id", userID,
			"error", err,
		)
		return nil, err
	}

	s.logger.Info("user profile updated successfully", "user_id", userID)

	return s.GetProfile(ctx, userID)
}
