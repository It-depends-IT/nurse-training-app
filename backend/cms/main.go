package main

import (
	"backend/cms/routes"
	"backend/shared/authtoken"
	"backend/shared/config"
	"backend/shared/database"
	"backend/shared/httpapi"
	"backend/shared/logging"
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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

	tokens, err := authtoken.NewManager(db, cfg.JWTSecret)
	if err != nil {
		logger.Error("failed to configure tokens", "error", err)
		os.Exit(1)
	}

	r := newRouter(db, tokens)

	if err := r.Run(":" + cfg.Port); err != nil {
		logger.Error("failed to start server", "error", err)
		os.Exit(1)
	}
}

func newRouter(db *gorm.DB, tokens *authtoken.Manager) *gin.Engine {
	r := gin.Default()

	api := humagin.New(r, httpapi.Config("CMS API", "0.1.0", "Content management API", "/api/cms"))
	cms := huma.NewGroup(api, "/api/cms")
	httpapi.RequireAuth(cms, tokens)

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

	return r
}
