package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"backend/shared/config"
	"backend/shared/database"
	"backend/shared/logging"
	"backend/shared/models"
	"backend/shared/models/enums"
)

const serviceName = "db-manager"

func main() {
	logger := logging.New(serviceName)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Connect(ctx, cfg.DatabaseURL, logger)
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer database.Close(db)
	logger.Info("database connection established")

	if err := migrate(db.WithContext(ctx), enums.All(), models.All(), logger); err != nil {
		logger.Error("migration failed", "error", err)
		database.Close(db)
		os.Exit(1)
	}

	logger.Info("migration completed")
}
