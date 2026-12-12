package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	natsgo "github.com/nats-io/nats.go"
	"github.com/thoufeee/common-system/constants"
	"github.com/thoufeee/common-system/middleware"
	"github.com/thoufeee/common-system/nats"
	"github.com/thoufeee/profile-system/config"
	"github.com/thoufeee/profile-system/db"
	"github.com/thoufeee/profile-system/handlers"
	"github.com/thoufeee/profile-system/repository"
	"github.com/thoufeee/profile-system/routes"
	"github.com/thoufeee/profile-system/services"
)

// entry point
func main() {

	if err := run(); err != nil {
		log.Printf("Profile Service failed: %v", err)
		os.Exit(1)
	}

}

// to run service
func run() error {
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

	// Initialize NATS client
	natsCfg := nats.Config{
		URL:            cfg.NATSURL,
		ClientName:     cfg.NATSClientName,
		ConnectTimeout: 5 * time.Second,
		ReconnectWait:  2 * time.Second,
		MaxReconnects:  -1,
	}

	natsConn, err := nats.NewClient(natsCfg, logger)
	if err != nil {
		logger.Error("NATS initialization failed", "error", err)
		os.Exit(1)
	}

	defer func() {
		if err := natsConn.Close(); err != nil {
			logger.Error("NATS shutdown failed", "error", err)
		}
	}()

	logger.Info("NATS connection initialized successfully")

	// Initialize JetStream stream.
	streamConfig := natsgo.StreamConfig{
		Name: cfg.NATSStream,
		Subjects: []string{
			"user.created",
			"user.deleted",
			"trainer.registered",
			"trainer.approved",
			"trainer.rejected",
			"deadletter.>",
		},
		Retention: natsgo.LimitsPolicy,
		Storage:   natsgo.FileStorage,
	}

	if err := natsConn.EnsureStream(streamConfig, logger); err != nil {
		return fmt.Errorf("failed to initialize NATS stream: %w", err)
	}

	// Initialize PostgreSQL idempotency store
	idempotencyStore := repository.NewGormIdempotencyStore(database)

	// Initialize NATS event handler
	natsHandler := handlers.NewNATSHandler(
		database,
		logger,
	)

	logger.Info("NATS event handler initialized")

	// Initialize NATS consumer service
	consumerCtx, cancelConsumers := context.WithCancel(context.Background())
	defer cancelConsumers()

	consumerService := services.NewNATSConsumerService(
		natsConn,
		natsHandler,
		idempotencyStore,
		logger,
	)

	if err := consumerService.Start(consumerCtx, cfg.NATSStream); err != nil {
		logger.Error("failed to start NATS consumers", "error", err)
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
	port := cfg.AppPort
	slog.Info("profile Service is running", "port", port)

	// Create HTTP server
	server := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	// Listen for termination signals
	shutdownCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Start HTTP server
	serverErrors := make(chan error, 1)

	go func() {
		logger.Info("Profile Service HTTP server started", "port", port)

		serverErrors <- server.ListenAndServe()
	}()

	// Wait for shutdown signal or server failure
	select {
	case <-shutdownCtx.Done():
		logger.Info("shutdown signal received")

	case err := <-serverErrors:
		if err != nil && err != http.ErrServerClosed {
			logger.Error("HTTP server failed", "error", err)
		}
	}

	// Gracefully shut down HTTP server
	httpCtx, cancelHTTP := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancelHTTP()

	if err := server.Shutdown(httpCtx); err != nil {
		logger.Error("HTTP server shutdown failed", "error", err)

		if closeErr := server.Close(); closeErr != nil {
			logger.Error("HTTP server forced shutdown failed", "error", closeErr)
		}
	}

	// Stop NATS consumers
	cancelConsumers()

	// Wait for consumers with a timeout
	consumerShutdownCtx, cancelConsumerShutdown := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancelConsumerShutdown()

	if err := consumerService.Wait(consumerShutdownCtx); err != nil {
		logger.Error("NATS consumer shutdown failed", "error", err)
	}

	logger.Info("NATS consumers stopped")

	logger.Info("Profile Service shutdown completed")

	return nil

}
