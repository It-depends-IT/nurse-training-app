package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gorm.io/gorm"

	"backend/shared/config"
	"backend/shared/database"
	"backend/shared/httpx"
	"backend/shared/logging"
	"backend/shared/server"
)

const serviceName = "courses"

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

	mux := http.NewServeMux()
	mux.HandleFunc("GET /demo", demoHandler(db))

	if err := server.Run(ctx, ":"+cfg.Port, mux, logger); err != nil {
		logger.Error("server error", "error", err)
	}
}

func demoHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var dbTime time.Time
		if err := db.WithContext(r.Context()).Raw("SELECT now()").Row().Scan(&dbTime); err != nil {
			httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "database unavailable"})
			return
		}

		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"service":  serviceName,
			"message":  "Hello from the " + serviceName + " service",
			"database": map[string]any{"time": dbTime},
		})
	}
}
