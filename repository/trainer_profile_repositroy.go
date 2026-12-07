package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/thoufeee/profile-system/models"
	"gorm.io/gorm"
)

type TrainerProfileRepository struct {
	db *gorm.DB
}

func NewTrainerProfileRepository(db *gorm.DB) *TrainerProfileRepository {
	return &TrainerProfileRepository{
		db: db,
	}
}

// create trainer profile
func (r *TrainerProfileRepository) Create(
	ctx context.Context,
	profile *models.TrainerProfile,
) error {
	return r.db.WithContext(ctx).Create(profile).Error
}

// get trainer profile by id
func (r *TrainerProfileRepository) GetByUserID(
	ctx context.Context,
	userID uuid.UUID,
) (*models.TrainerProfile, error) {
	var profile models.TrainerProfile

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

// update trainer profile
func (r *TrainerProfileRepository) Update(
	ctx context.Context,
	profile *models.TrainerProfile,
) error {
	return r.db.WithContext(ctx).Save(profile).Error
}

// delete trainer profile
func (r *TrainerProfileRepository) Delete(
	ctx context.Context,
	userID uuid.UUID,
) error {
	result := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Delete(&models.TrainerProfile{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
