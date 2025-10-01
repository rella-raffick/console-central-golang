package database

import (
	"console-central/internal/config"
	"console-central/pkg/logger"
	"context"
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func Connect(cfg *config.Config, log logger.Logger) (*gorm.DB, error) {
	dsn := cfg.GetDatabaseDSN()

	log.WithField("host", cfg.Database.Host).Info("Connecting to the database")

	var gormLogLevel gormlogger.LogLevel

	if cfg.Server.Environment == "development" {
		gormLogLevel = gormlogger.Info
	} else {
		gormLogLevel = gormlogger.Error
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormLogLevel),
	})
	if err != nil {
		log.WithField("error", err).Error("Failed to connect to the database")
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.WithField("error", err).Error("Failed to get database instance")
		return nil, err
	}

	sqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.Database.ConnMaxLifetime)

	log.Info("Database connection established")

	return db, nil
}

func Close(db *gorm.DB, log logger.Logger) error {
	sqlDB, err := db.DB()
	if err != nil {
		log.WithField("error", err).Error("Failed to get database instance for closing")
		return err
	}

	if err := sqlDB.Close(); err != nil {
		log.WithField("error", err).Error("Failed to close the database connection")
		return err
	}

	log.Info("Database connection closed")
	return nil
}

func HealthCheck(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get database instance: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	return nil
}
