package main

import (
	"log"
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/thoufeee/common-system/constants"
	"github.com/thoufeee/common-system/middleware"
	"github.com/thoufeee/profile-system/config"
	"github.com/thoufeee/profile-system/db"
	"github.com/thoufeee/profile-system/handlers"
	"github.com/thoufeee/profile-system/repository"
	"github.com/thoufeee/profile-system/routes"
	"github.com/thoufeee/profile-system/services"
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

	// auto migrate
	if err := db.MigrateDB(database, logger); err != nil {
		logger.Error("migration initialization failed", "error", err)
		os.Exit(1)
	}

	// Initialize repositories
	userRepo := repository.NewUserProfileRepository(database)
	trainerRepo := repository.NewTrainerProfileRepository(database)

	// Initialize services
	userService := services.NewUserProfileService(
		userRepo,
		logger,
	)

	trainerService := services.NewTrainerProfileService(
		trainerRepo,
		logger,
	)

	// Initialize handlers
	userHandler := handlers.NewUserProfileHandler(
		userService,
		logger,
	)

	trainerHandler := handlers.NewTrainerProfileHandler(
		trainerService,
		logger,
	)

	// Initialize Gin
	gin.SetMode(gin.ReleaseMode)

	//  auth, authorization middlewares
	authMiddleware := middleware.Authentication(cfg.JWTSECRET)

	trainerRoleMiddleware := middleware.RequireRoles(constants.RoleTrainer)

	// initializing gin

	router := gin.New()

	// Initialize router
	routes.NewRouter(
		router,
		userHandler,
		trainerHandler,
		authMiddleware,
		trainerRoleMiddleware,
	)

	// Start HTTP server
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	slog.Info("profile Service is running", "port", port)

	if err := router.Run(":" + port); err != nil {
		slog.Error("profile Service failed to start", "error", err)
		os.Exit(1)
	}
}
