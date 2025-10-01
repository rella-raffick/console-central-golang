package main

import (
	"console-central/internal/config"
	"console-central/internal/database"
	"console-central/pkg/logger"
	"fmt"

	"log"
)

func main() {

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	log.Println("Config loaded successfully:", cfg)

	// Initialize logger

	logger, err := logger.NewZerologger(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	logger.Info("Logger initialized successfully")

	// Connect to the database
	db, err := database.Connect(cfg, logger)
	if err != nil {
		logger.Fatal("Failed to connect to the database: " + err.Error())
	}
	logger.Info("Database connected successfully")

	// Health check (ping)
	if err := database.HealthCheck(db); err != nil {
		logger.WithField("error", err).Fatal("Database health check failed")
	}
	logger.Info("Database health check successful")

	defer func() {
		if err := database.Close(db, logger); err != nil {
			logger.WithField("error", err).Error("Failed to close the database connection")
		} else {
			logger.Info("Database connection closed successfully")
		}
	}()

	logger.Info("Application started successfully")

	fmt.Println("RequestID Logger Example")
	requestLogger := logger.WithContext("12345")
	requestLogger.Info("This is a log message with request ID context")
	requestLogger.WithField("user", "john_doe").Info("User-specific log message")
}
