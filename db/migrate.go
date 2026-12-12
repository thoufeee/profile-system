package db

import (
	"log/slog"

	"github.com/thoufeee/profile-system/models"
	"gorm.io/gorm"
)

// func for auto migrations
func MigrateDB(database *gorm.DB, logger *slog.Logger) error {
	logger.Info("starting database migration")

	err := database.AutoMigrate(
		&models.UserProfile{},
		&models.TrainerProfile{},
		&models.ProcessedEvent{},
	)
	if err != nil {
		logger.Error("database migration failed", "error", err)
		return err
	}

	logger.Info("database migration completed successfully")
	return nil
}
