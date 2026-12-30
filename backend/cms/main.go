package main

import (
	"backend/cms/repositories"
	"backend/cms/routes"
	"backend/cms/services"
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
	"backend/shared/resilience"
	"backend/shared/storage"
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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

	files, err := storage.NewCDN(ctx, cfg.CDN, logger)
	if err != nil {
		logger.Error("failed to configure cdn", "error", err)
		os.Exit(1)
	}
	if err := files.Links.Register(db); err != nil {
		logger.Error("failed to register cdn links", "error", err)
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

	r := newRouter(db, tokens, publisher, files, shared, logger, certificateService, optionService)

	if err := httpserver.Run(ctx, cfg.Port, r, logger); err != nil {
		logger.Error("failed to start server", "error", err)
		os.Exit(1)
	}
}

func newRouter(db *gorm.DB, tokens *authtoken.Manager, publisher *queue.Publisher, files *storage.CDN, shared *cache.Cache, logger *slog.Logger, certificates *services.CertificateService, optionService *services.OptionService) *gin.Engine {
	r := httpserver.NewRouter(logger)
	r.GET(health.Path, gin.WrapH(health.Handler(map[string]health.Check{
		"database": func(ctx context.Context) error { return database.Ping(ctx, db) },
	})))

	api := humagin.New(r, httpapi.Config("CMS API", "0.1.0", "Content management API", "/api/cms"))
	cms := huma.NewGroup(api, "/api/cms")
	httpapi.TrackClient(cms)
	httpapi.InvalidateOnWrite(cms, shared, changedNamespaces)
	httpapi.RequireAuth(cms, tokens)
	httpapi.LoadPermissions(cms, tokens)
	httpapi.AuditDenials(cms, db, logger)
	httpapi.CacheResponses(cms, shared, responsePolicy)

	routes.UserRoutes(cms, db)
	routes.TheoryRoutes(cms, db)
	routes.CaseRoutes(cms, db, certificates, logger, optionService)
	routes.CompanyDepartmentRoutes(cms, db)
	routes.CompanyRoutes(cms, db)
	routes.CompanyBrandingRoutes(cms, db)
	routes.CourseReminderSettingRoutes(cms, db)
	routes.AssetRoutes(cms, db, files, logger)
	routes.ModuleRoutes(cms, db, publisher, logger)
	routes.OptionRoutes(cms, db)
	routes.QuestionRoutes(cms, db)
	routes.TermRoutes(cms, db)
	routes.UserCaseProgressRoutes(cms, db)
	routes.UserDepartmentRoutes(cms, db)
	routes.AuditLogRoutes(cms, db)

	return r
}

var (
	writes = map[string][]string{
		"Companies":                {cache.Org},
		"Company departments":      {cache.Org},
		"Company brandings":        {cache.Org},
		"Course reminder settings": {cache.Org},
		"Assets":                   {cache.Org, cache.Content},
		"Users":                    {cache.Users},
		"User departments":         {cache.Users},
		"Modules":                  {cache.Content, cache.Progress},
		"Theories":                 {cache.Content, cache.Progress},
		"Cases":                    {cache.Content, cache.Progress},
		"Terms":                    {cache.Content, cache.Progress},
		"Questions":                {cache.Content, cache.Progress},
		"Options":                  {cache.Content, cache.Progress},
		"User case progress":       {cache.Progress},
	}

	reads = map[string][]string{
		"Companies":                {cache.Org},
		"Company departments":      {cache.Org},
		"Company brandings":        {cache.Org},
		"Course reminder settings": {cache.Org},
		"Assets":                   {cache.Org},
		"Users":                    {cache.Users, cache.Org},
		"User departments":         {cache.Users, cache.Org},
		"Modules":                  {cache.Content, cache.Org},
		"Theories":                 {cache.Content, cache.Org},
		"Cases":                    {cache.Content, cache.Org},
		"Terms":                    {cache.Content, cache.Org},
		"Questions":                {cache.Content, cache.Org},
		"Options":                  {cache.Content, cache.Org},
		"User case progress":       {cache.Users, cache.Progress, cache.Activity, cache.Content},
	}

	accountDeletes = map[string]bool{
		"Companies": true,
		"Users":     true,
	}
	contentDeletes = slices.DeleteFunc(slices.Clone(cache.Global), func(ns string) bool {
		return ns == cache.Accounts
	})
)

func changedNamespaces(ctx huma.Context) []string {
	tag := firstTag(ctx.Operation())
	namespaces, known := writes[tag]
	switch {
	case !known || ctx.Method() == http.MethodDelete && accountDeletes[tag]:
		return cache.Global
	case ctx.Method() == http.MethodDelete:
		namespaces = contentDeletes
	}
	if id, ok := changedUser(ctx, tag); ok {
		namespaces = append(slices.Clip(namespaces), cache.User(id))
	}
	return namespaces
}

func changedUser(ctx huma.Context, tag string) (uuid.UUID, bool) {
	param := "userId"
	if tag == "Users" {
		param = "id"
	}
	id, err := uuid.Parse(ctx.Param(param))
	return id, err == nil
}

func responsePolicy(op *huma.Operation) (httpapi.ResponsePolicy, bool) {
	namespaces, ok := reads[firstTag(op)]
	if !ok {
		return httpapi.ResponsePolicy{}, false
	}
	return httpapi.ResponsePolicy{Namespaces: append([]string{cache.Accounts}, namespaces...), PerUser: true}, true
}

func firstTag(op *huma.Operation) string {
	if len(op.Tags) == 0 {
		return ""
	}
	return op.Tags[0]
}
