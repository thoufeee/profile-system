package config

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	// app
	AppEnv  string
	AppPort string

	// psql
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	// jwt
	JWTSECRET string

	// nats
	NATSURL        string
	NATSClientName string
	NATSStream     string
}

func LoadConfig(logger *slog.Logger) (*Config, error) {

	if err := godotenv.Load("config/.env"); err != nil {
		logger.Warn("environment file not found, using system environment variables")
	}

	cfg := &Config{
		AppEnv:  os.Getenv("APP_ENV"),
		AppPort: os.Getenv("APP_PORT"),

		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		DBSSLMode:  os.Getenv("DB_SSLMODE"),

		JWTSECRET: os.Getenv("JWT_SECRET"),

		NATSURL:        os.Getenv("NATS_URL"),
		NATSClientName: os.Getenv("NATS_CLIENT_NAME"),
		NATSStream:     os.Getenv("NATS_STREAM"),
	}

	if cfg.AppEnv == "" {
		cfg.AppEnv = "development"
	}

	if cfg.AppPort == "" {
		cfg.AppPort = "8081"
	}

	if cfg.DBPort == "" {
		cfg.DBPort = "5432"
	}

	if cfg.DBSSLMode == "" {
		cfg.DBSSLMode = "disable"
	}

	if cfg.NATSURL == "" {
		cfg.NATSURL = "nats://localhost:4222"
	}

	if cfg.NATSClientName == "" {
		cfg.NATSClientName = "profile-system"
	}

	if cfg.NATSStream == "" {
		cfg.NATSStream = "FITNESS_EVENTS"
	}

	if cfg.DBHost == "" ||
		cfg.DBUser == "" ||
		cfg.DBPassword == "" ||
		cfg.DBName == "" ||
		cfg.JWTSECRET == "" {

		logger.Error("required database configuration is missing")

		return nil, fmt.Errorf("missing required database configuration")
	}

	logger.Info(
		"configuration loaded successfully",
		"app_env", cfg.AppEnv,
		"app_port", cfg.AppPort,
		"db_host", cfg.DBHost,
		"db_name", cfg.DBName,
	)

	return cfg, nil
}
