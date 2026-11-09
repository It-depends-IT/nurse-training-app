package main

import (
	"backend/cms/routes"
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
	"backend/shared/logging"
	"backend/shared/server"
)

const serviceName = "cms"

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
	r.GET("/ping", pingHandler)
	r.GET("/demo", demoHandler(db))

	// Register routes
	routes.UserRoutes(r, db)

	// Run
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	if err := server.Run(ctx, ":"+cfg.Port, r, logger); err != nil {
		logger.Error("server error", "error", err)
	}
}

func pingHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "pong"})
}

func demoHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var dbTime time.Time
		if err := db.WithContext(c.Request.Context()).Raw("SELECT now()").Row().Scan(&dbTime); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "database unavailable"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"service":  serviceName,
			"message":  "Hello from the " + serviceName + " service",
			"database": gin.H{"time": dbTime},
		})
	}
}
