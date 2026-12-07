package main

import (
	"log"
	"log/slog"
	"os"

	"github.com/thoufeee/profile-system/config"
	"github.com/thoufeee/profile-system/db"
)

// entry point
func main() {

	// for loggres
	logger := slog.New(
		slog.NewJSONHandler(
			os.Stdout,
			&slog.HandlerOptions{
				Level: slog.LevelInfo,
			},
		),
	)

	// Load configuration
	cfg, err := config.LoadConfig(logger)
	if err != nil {
		log.Fatal("configuration initialization failed: ", err)
	}

	// Connect database
	database, err := db.ConnectPostgres(cfg, logger)
	if err != nil {
		logger.Error("database initialization failed", "error", err)
		os.Exit(1)
	}

	sqlDB, err := database.DB()
	if err != nil {
		logger.Error("failed to get database connection", "error", err)
		os.Exit(1)
	}
	defer sqlDB.Close()

	if err := db.MigrateDB(database, logger); err != nil {
		logger.Error("migration initialization failed", "error", err)
		os.Exit(1)
	}

	logger.Info("profile service initialized successfully")
}
