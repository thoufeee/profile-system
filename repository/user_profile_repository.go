package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/thoufeee/profile-system/models"
	"gorm.io/gorm"
)

type UserProfileRepository struct {
	db *gorm.DB
}

func NewUserProfileRepository(db *gorm.DB) *UserProfileRepository {
	return &UserProfileRepository{
		db: db,
	}
}

// for create user profile
func (r *UserProfileRepository) Create(
	ctx context.Context,
	profile *models.UserProfile,
) error {
	return r.db.WithContext(ctx).Create(profile).Error
}

// getting user by id
func (r *UserProfileRepository) GetByUserID(
	ctx context.Context,
	userID uuid.UUID,
) (*models.UserProfile, error) {
	var profile models.UserProfile

	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		First(&profile).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}

	return &profile, nil
}

// update user
func (r *UserProfileRepository) Update(
	ctx context.Context,
	profile *models.UserProfile,
) error {
	return r.db.WithContext(ctx).Save(profile).Error
}

// delete user
func (r *UserProfileRepository) Delete(
	ctx context.Context,
	userID uuid.UUID,
) error {
	result := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Delete(&models.UserProfile{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
