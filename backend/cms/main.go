package main

import (
	"backend/cms/repositories"
	"backend/cms/routes"
	"backend/cms/services"
	"backend/shared/authtoken"
	"backend/shared/config"
	"backend/shared/database"
	"backend/shared/health"
	"backend/shared/httpapi"
	"backend/shared/httpserver"
	"backend/shared/logging"
	"backend/shared/queue"
	"backend/shared/resilience"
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

const serviceName = "cms"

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

	dbOptions := database.ServiceOptions
	dbOptions.ReadHost = cfg.DatabaseReadHost
	db, err := database.Connect(ctx, cfg.DatabaseURL, logger, dbOptions)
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

	files, err := storage.NewCDN(ctx, cfg.CDN, logger)
	if err != nil {
		logger.Error("failed to configure cdn", "error", err)
		os.Exit(1)
	}
	err = resilience.RetryStartup(ctx, logger, "cdn", time.Minute, files.Setup)
	if err != nil {
		logger.Warn("failed to set up cdn bucket", "bucket", files.Bucket, "error", err)
	}

	optionRepo := repositories.NewOptionRepository(db)
	optionService := services.NewOptionService(optionRepo)

	certificateRepo := repositories.NewCertificateRepository(db)
	certificateService := services.NewCertificateService(certificateRepo, publisher)

	r := newRouter(db, tokens, publisher, files, logger, certificateService, optionService)

	if err := httpserver.Run(ctx, cfg.Port, r, logger); err != nil {
		logger.Error("failed to start server", "error", err)
		os.Exit(1)
	}
}

func newRouter(db *gorm.DB, tokens *authtoken.Manager, publisher *queue.Publisher, files *storage.CDN, logger *slog.Logger, certificates *services.CertificateService, optionService *services.OptionService) *gin.Engine {
	r := httpserver.NewRouter(logger)
	r.GET(health.Path, gin.WrapH(health.Handler(map[string]health.Check{
		"database": func(ctx context.Context) error { return database.Ping(ctx, db) },
	})))

	api := humagin.New(r, httpapi.Config("CMS API", "0.1.0", "Content management API", "/api/cms"))
	cms := huma.NewGroup(api, "/api/cms")
	httpapi.RequireAuth(cms, tokens)
	httpapi.LoadPermissions(cms, tokens)

	routes.UserRoutes(cms, db)
	routes.TheoryRoutes(cms, db)
	routes.CaseRoutes(cms, db, certificates, logger, optionService)
	routes.CompanyDepartmentRoutes(cms, db)
	routes.CompanyRoutes(cms, db)
	routes.CompanyBrandingRoutes(cms, db)
	routes.AssetRoutes(cms, db, files, logger)
	routes.ModuleRoutes(cms, db, publisher, logger)
	routes.OptionRoutes(cms, db)
	routes.QuestionRoutes(cms, db)
	routes.TermRoutes(cms, db)
	routes.UserCaseProgressRoutes(cms, db)
	routes.UserDepartmentRoutes(cms, db)

	return r
}
