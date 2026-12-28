package main

import (
	"backend/auth/repositories"
	"backend/auth/routes"
	"backend/auth/services"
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
	"backend/shared/turnstile"
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	serviceName           = "auth"
	webAuthnRPDisplayName = "Nurse Training"
)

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

	webAuthn, err := webauthn.New(&webauthn.Config{
		RPID:          cfg.WebAuthnRPID,
		RPDisplayName: webAuthnRPDisplayName,
		RPOrigins:     cfg.WebAuthnOrigins,
	})
	if err != nil {
		logger.Error("failed to configure webauthn", "error", err)
		os.Exit(1)
	}

	verifier, err := turnstile.NewVerifier(cfg.TurnstileSecretKey, logger)
	if err != nil {
		logger.Error("failed to configure turnstile", "error", err)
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
	brandings := services.NewBrandingService(repositories.NewCompanyBrandingRepository(db), links)
	brandings.Cache = shared

	r := newRouter(db, tokens, webAuthn, publisher, verifier, brandings, shared, logger)

	if err := httpserver.Run(ctx, cfg.Port, r, logger); err != nil {
		logger.Error("failed to start server", "error", err)
		os.Exit(1)
	}
}

func newRouter(
	db *gorm.DB,
	tokens *authtoken.Manager,
	webAuthn *webauthn.WebAuthn,
	publisher *queue.Publisher,
	verifier *turnstile.Verifier,
	brandings *services.BrandingService,
	shared *cache.Cache,
	logger *slog.Logger,
) *gin.Engine {
	r := httpserver.NewRouter(logger)
	r.GET(health.Path, gin.WrapH(health.Handler(map[string]health.Check{
		"database": func(ctx context.Context) error { return database.Ping(ctx, db) },
	})))

	api := humagin.New(r, httpapi.Config("Auth API", "0.1.0", "Authentication API", "/api/auth"))
	auth := huma.NewGroup(api, "/api/auth")
	httpapi.TrackClient(auth)
	httpapi.InvalidateOnWrite(auth, shared, changedNamespaces)
	httpapi.CacheResponses(auth, shared, responsePolicy)

	human := huma.NewGroup(auth)
	httpapi.RequireTurnstile(human, verifier)

	routes.AuthRoutes(auth, db, tokens, verifier, publisher, webAuthn.Config.RPOrigins, brandings, logger)
	routes.PasskeyRoutes(human, db, tokens, webAuthn, brandings)
	routes.SessionRoutes(auth, db, tokens)
	routes.RoleRoutes(auth, db, tokens, logger)
	routes.UserRoleRoutes(auth, db, tokens, logger)
	routes.PasswordResetRoutes(human, db, publisher, webAuthn.Config.RPOrigins, logger)
	routes.EmailVerificationRoutes(human, db, publisher, webAuthn.Config.RPOrigins, logger)

	return r
}

func responsePolicy(op *huma.Operation) (httpapi.ResponsePolicy, bool) {
	switch op.OperationID {
	case "Me":
		return httpapi.ResponsePolicy{Namespaces: []string{cache.Org, cache.Accounts}, PerUser: true}, true
	case "GetPasskeys", "GetRoles", "GetRole":
		return httpapi.ResponsePolicy{Namespaces: []string{cache.Accounts}, PerUser: true}, true
	case "GetUserRoles":
		return httpapi.ResponsePolicy{Namespaces: []string{cache.Accounts, cache.Users}, PerUser: true}, true
	}
	return httpapi.ResponsePolicy{}, false
}

func changedNamespaces(ctx huma.Context) []string {
	operation := ctx.Operation().OperationID
	switch {
	case roleWrites[operation]:
		return []string{cache.Accounts}
	case writesWithoutUserChanges[operation]:
		return nil
	}

	namespaces := []string{cache.Users}
	if id, err := uuid.Parse(ctx.Param("userId")); err == nil {
		namespaces = append(namespaces, cache.User(id))
	}
	return namespaces
}

var roleWrites = map[string]bool{
	"PostRole":   true,
	"UpdateRole": true,
	"DeleteRole": true,
}

var writesWithoutUserChanges = map[string]bool{
	"Login":                    true,
	"LoginTwoFactor":           true,
	"BeginPasskeyLogin":        true,
	"FinishPasskeyLogin":       true,
	"Logout":                   true,
	"DeleteSession":            true,
	"ForgotPassword":           true,
	"ResendEmailVerification":  true,
	"SetupTwoFactor":           true,
	"BeginPasskeyRegistration": true,
}
