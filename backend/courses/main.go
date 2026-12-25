package main

import (
	"backend/courses/routes"
	"backend/shared/audit"
	"backend/shared/authtoken"
	"backend/shared/cache"
	"backend/shared/config"
	"backend/shared/database"
	"backend/shared/health"
	"backend/shared/httpapi"
	"backend/shared/httpserver"
	"backend/shared/logging"
	"backend/shared/metrics"
	"backend/shared/queue"
	"backend/shared/storage"
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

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

	metrics.Serve(ctx, serviceName, cfg.MetricsPort, logger)

	dbOptions := database.ServiceOptions
	dbOptions.Host = cfg.DatabaseHost
	dbOptions.ReadHost = cfg.DatabaseReadHost
	db, err := database.Connect(ctx, cfg.DatabaseURL, logger, dbOptions)
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer database.Close(db)
	logger.Info("database connection established")

	if err := audit.Register(db, serviceName); err != nil {
		logger.Error("failed to register audit logs", "error", err)
		os.Exit(1)
	}

	shared, err := cache.New(cfg.ValkeyURL, logger)
	if err != nil {
		logger.Error("failed to configure cache", "error", err)
		os.Exit(1)
	}
	defer shared.Close()

	tokens, err := authtoken.NewManager(db, cfg.JWTSecret)
	if err != nil {
		logger.Error("failed to configure tokens", "error", err)
		os.Exit(1)
	}
	tokens.Cache = shared

	if cfg.RabbitMQURL == "" {
		logger.Error("failed to load config", "error", "RABBITMQ_URL is not set")
		os.Exit(1)
	}

	publisher := queue.NewPublisher(cfg.RabbitMQURL, logger)
	defer publisher.Close()
	connectCtx, cancelConnect := context.WithTimeout(ctx, 5*time.Second)
	err = publisher.Connect(connectCtx)
	cancelConnect()
	if err != nil {
		logger.Warn("failed to connect to rabbitmq, retrying on first publish", "error", err)
	} else {
		logger.Info("rabbitmq connection established")
	}

	files, err := storage.New(ctx, cfg.S3, logger)
	if err != nil {
		logger.Error("failed to configure storage", "error", err)
		os.Exit(1)
	}

	links, err := storage.NewLinks(cfg.CDN.PublicURL)
	if err != nil {
		logger.Error("failed to configure cdn links", "error", err)
		os.Exit(1)
	}
	if err := links.Register(db); err != nil {
		logger.Error("failed to register cdn links", "error", err)
		os.Exit(1)
	}

	r := newRouter(db, tokens, publisher, files, shared, logger)

	if err := httpserver.Run(ctx, cfg.Port, r, logger); err != nil {
		logger.Error("failed to start server", "error", err)
		os.Exit(1)
	}
}

func newRouter(
	db *gorm.DB,
	tokens *authtoken.Manager,
	publisher *queue.Publisher,
	files *storage.Storage,
	shared *cache.Cache,
	logger *slog.Logger,
) *gin.Engine {
	r := httpserver.NewRouter(logger)
	r.GET(health.Path, gin.WrapH(health.Handler(map[string]health.Check{
		"database": func(ctx context.Context) error { return database.Ping(ctx, db) },
	})))

	api := humagin.New(r, httpapi.Config("Courses API", "0.1.0", "Course content API for trainees", "/api/courses"))
	courses := huma.NewGroup(api, "/api/courses")
	httpapi.TrackClient(courses)
	httpapi.InvalidateOnWrite(courses, shared, func(huma.Context) []string {
		return []string{cache.Activity}
	})
	httpapi.RequireAuth(courses, tokens)
	httpapi.CacheResponses(courses, shared, responsePolicy)

	routes.ModuleRoutes(courses, db)
	routes.TheoryRoutes(courses, db)
	routes.CaseRoutes(courses, db)
	routes.TermRoutes(courses, db)
	routes.QuestionRoutes(courses, db, publisher, files, logger)
	routes.CertificateRoutes(courses, db, publisher, files)

	return r
}

var (
	contentNamespaces  = []string{cache.Content, cache.Org}
	progressNamespaces = []string{cache.Content, cache.Org, cache.Progress}
)

func responsePolicy(op *huma.Operation) (httpapi.ResponsePolicy, bool) {
	if len(op.Tags) == 0 {
		return httpapi.ResponsePolicy{}, false
	}
	switch op.Tags[0] {
	case "Modules", "Theory", "Terms":
		return httpapi.ResponsePolicy{Namespaces: contentNamespaces, PerUser: true}, true
	case "Cases", "Questions", "Certificates":
		return httpapi.ResponsePolicy{Namespaces: progressNamespaces, PerUser: true}, true
	}
	return httpapi.ResponsePolicy{}, false
}
