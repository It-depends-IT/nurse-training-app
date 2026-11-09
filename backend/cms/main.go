package main

import (
	"backend/cms/routes"
	"backend/shared/config"
	"backend/shared/database"
	"backend/shared/logging"
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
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

	cms := r.Group("/cms")

	routes.UserRoutes(cms, db)
	routes.TheoryRoutes(cms, db)
	routes.CaseRoutes(cms, db)
	routes.CompanyDepartmentRoutes(cms, db)
	routes.CompanyRoutes(cms, db)
	routes.ModuleRoutes(cms, db)
	routes.OptionRoutes(cms, db)
	routes.QuestionRoutes(cms, db)
	routes.TermRoutes(cms, db)
	routes.UserCaseProgressRoutes(cms, db)
	routes.UserDepartmentRoutes(cms, db)

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
