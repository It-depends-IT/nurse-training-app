package main

import (
	"backend/courses/routes"
	"backend/shared/authtoken"
	"backend/shared/config"
	"backend/shared/database"
	"backend/shared/health"
	"backend/shared/httpapi"
	"backend/shared/logging"
	"backend/shared/models/enums"
	"backend/shared/queue"
	"backend/shared/storage"
	"backend/shared/models/enums"
	"context"
	"log/slog"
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
	health.RunProbeIfRequested()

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

	if cfg.RabbitMQURL == "" {
		logger.Error("failed to load config", "error", "RABBITMQ_URL is not set")
		os.Exit(1)
	}

	publisher := queue.NewPublisher(cfg.RabbitMQURL)
	defer publisher.Close()
	if err := publisher.Connect(); err != nil {
		logger.Warn("failed to connect to rabbitmq, retrying on first publish", "error", err)
	} else {
		logger.Info("rabbitmq connection established")
	}

	files, err := storage.New(ctx, cfg.S3)
	if err != nil {
		logger.Error("failed to configure storage", "error", err)
		os.Exit(1)
	}

	r := newRouter(db, tokens, publisher, files, logger)

	if err := r.Run(":" + cfg.Port); err != nil {
		logger.Error("failed to start server", "error", err)
		os.Exit(1)
	}
}

func newRouter(
	db *gorm.DB,
	tokens *authtoken.Manager,
	publisher *queue.Publisher,
	files *storage.Storage,
	logger *slog.Logger,
) *gin.Engine {
	r := gin.New()
	r.Use(gin.LoggerWithConfig(gin.LoggerConfig{SkipPaths: []string{health.Path}}), gin.Recovery())
	r.GET(health.Path, gin.WrapH(health.Handler(map[string]health.Check{
		"database": func(ctx context.Context) error { return database.Ping(ctx, db) },
	})))

	api := humagin.New(r, httpapi.Config("Courses API", "0.1.0", "Course content API for trainees", "/api/courses"))
	courses := huma.NewGroup(api, "/api/courses")
	httpapi.RequireAuth(courses, tokens)
	httpapi.RequirePermission(courses, enums.PermissionResourceCourses)

	routes.ModuleRoutes(courses, db)
	routes.TheoryRoutes(courses, db)
	routes.CaseRoutes(courses, db)
	routes.TermRoutes(courses, db)
	routes.QuestionRoutes(courses, db, publisher, files, logger)
	routes.CertificateRoutes(courses, db, publisher, files)

	return r
}
