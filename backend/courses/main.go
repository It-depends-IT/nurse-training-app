package main

import (
	"backend/courses/routes"
	"backend/shared/config"
	"backend/shared/database"
	"backend/shared/httpapi"
	"backend/shared/logging"
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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

	r := newRouter(db)

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func newRouter(db *gorm.DB) *gin.Engine {
	r := gin.Default()

	api := humagin.New(r, httpapi.Config("Courses API", "0.1.0", "Course content API for trainees", "/courses"))
	courses := huma.NewGroup(api, "/courses")

	routes.ModuleRoutes(courses, db)
	routes.CaseRoutes(courses, db)

	return r
}
