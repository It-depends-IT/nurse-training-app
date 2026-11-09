package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"backend/shared/config"
	"backend/shared/database"
	"backend/shared/httpx"
	"backend/shared/logging"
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

	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	r.GET("GET /demo", func(c *gin.Context) {
		demoHandler(db)
	})

	if err := r.Run(); err != nil {
		log.Fatalf("failed to run server: %v", err)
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
