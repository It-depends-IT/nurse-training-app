package main

import (
	"backend/shared/audit"
	"backend/shared/cache"
	"backend/shared/config"
	"backend/shared/database"
	"backend/shared/logging"
	"backend/shared/models"
	"backend/shared/models/enums"
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"syscall"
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

	db, err := database.Connect(ctx, cfg.DatabaseURL, logger, database.MigrationOptions)
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer database.Close(db)
	logger.Info("database connection established")

	if err := audit.Register(db, serviceName); err != nil {
		logger.Error("failed to register audit logs", "error", err)
		database.Close(db)
		os.Exit(1)
	}

	if err := migrate(db.WithContext(ctx), enums.All(), models.All(), logger); err != nil {
		logger.Error("migration failed", "error", err)
		database.Close(db)
		os.Exit(1)
	}

	logger.Info("migration completed")

	if err := database.SetRoleDefaults(ctx, db, database.ServiceOptions); err != nil {
		logger.Error("failed to set role defaults", "error", err)
		database.Close(db)
		os.Exit(1)
	}

	if seedEnabled(logger) {
		if err := seed(db.WithContext(ctx), logger); err != nil {
			logger.Error("seeding failed", "error", err)
			database.Close(db)
			os.Exit(1)
		}
	}

	invalidateCache(ctx, cfg.ValkeyURL, logger)
}

func invalidateCache(ctx context.Context, url string, logger *slog.Logger) {
	shared, err := cache.New(url, logger)
	if err != nil {
		logger.Warn("failed to configure cache, cached data is used until it expires", "error", err)
		return
	}
	defer shared.Close()
	shared.Bump(ctx, cache.Global...)
}

func seedEnabled(logger *slog.Logger) bool {
	raw := os.Getenv("SEED_DATABASE")
	if raw == "" {
		return false
	}
	enabled, err := strconv.ParseBool(raw)
	if err != nil {
		logger.Warn("invalid SEED_DATABASE value, skipping seed", "value", raw)
		return false
	}
	return enabled
}
