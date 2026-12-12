package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/thoufeee/profile-system/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type transactionContextKey struct{}

// idemoptency store model
type GormIdempotencyStore struct {
	DB *gorm.DB
}

// for new store
func NewGormIdempotencyStore(db *gorm.DB) *GormIdempotencyStore {
	return &GormIdempotencyStore{
		DB: db,
	}
}

// checking the event ID
func (s *GormIdempotencyStore) ProcessOnce(
	ctx context.Context,
	eventID string,
	process func(context.Context) error,
) error {
	if s.DB == nil {
		return fmt.Errorf("database connection is required")
	}

	if eventID == "" {
		return fmt.Errorf("event ID is required")
	}

	if process == nil {
		return fmt.Errorf("event processor is required")
	}

	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		record := models.ProcessedEvent{
			EventID:     eventID,
			ProcessedAt: time.Now().UTC(),
		}

		result := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "event_id"}},
			DoNothing: true,
		}).Create(&record)

		if result.Error != nil {
			return result.Error
		}

		// Event was already processed
		if result.RowsAffected == 0 {
			return nil
		}

		// Pass the transaction to the event handler
		txCtx := context.WithValue(
			ctx,
			transactionContextKey{},
			tx,
		)

		return process(txCtx)
	})
}

// DBFromContext returns the active transaction when available
// Otherwise, it returns the original database connection
func DBFromContext(ctx context.Context, fallback *gorm.DB) *gorm.DB {
	tx, ok := ctx.Value(transactionContextKey{}).(*gorm.DB)
	if ok && tx != nil {
		return tx
	}

	return fallback
}
