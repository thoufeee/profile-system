package db

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/thoufeee/profile-system/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// to connect psql
func ConnectPostgres(
	cfg *config.Config,
	logger *slog.Logger,
) (*gorm.DB, error) {

	logger.Info("connecting to profile database")

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBSSLMode,
	)

	database, err := gorm.Open(
		postgres.Open(dsn),
		&gorm.Config{},
	)

	if err != nil {
		logger.Error(
			"failed to initialize database connection",
			"error", err,
		)

		return nil, fmt.Errorf(
			"failed to connect to profile database: %w",
			err,
		)
	}

	sqlDB, err := database.DB()
	if err != nil {
		logger.Error(
			"failed to get underlying database connection",
			"error", err,
		)

		return nil, fmt.Errorf("failed to get database connection: %w", err)
	}

	// Connection pool configuration
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)
	sqlDB.SetConnMaxIdleTime(2 * time.Minute)

	// Verify database connection
	if err := sqlDB.Ping(); err != nil {
		logger.Error(
			"database ping failed",
			"error", err,
		)

		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	logger.Info(
		"profile database connected successfully",
		"database", cfg.DBName,
	)

	return database, nil
}
