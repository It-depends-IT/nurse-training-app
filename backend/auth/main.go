package main

import (
	"backend/auth/routes"
	"backend/shared/authtoken"
	"backend/shared/config"
	"backend/shared/database"
	"backend/shared/health"
	"backend/shared/httpapi"
	"backend/shared/httpserver"
	"backend/shared/logging"
	"backend/shared/queue"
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

	db, err := database.Connect(ctx, cfg.DatabaseURL, logger, database.ServiceOptions)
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

	r := newRouter(db, tokens, webAuthn, publisher, verifier, logger)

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
	logger *slog.Logger,
) *gin.Engine {
	r := httpserver.NewRouter()
	r.GET(health.Path, gin.WrapH(health.Handler(map[string]health.Check{
		"database": func(ctx context.Context) error { return database.Ping(ctx, db) },
	})))

	api := humagin.New(r, httpapi.Config("Auth API", "0.1.0", "Authentication API", "/api/auth"))
	auth := huma.NewGroup(api, "/api/auth")
	httpapi.TrackClient(auth)

	// Everything except sessions and roles needs a Turnstile token.
	human := huma.NewGroup(auth)
	httpapi.RequireTurnstile(human, verifier)

	routes.AuthRoutes(human, db, tokens, publisher, webAuthn.Config.RPOrigins, logger)
	routes.PasskeyRoutes(human, db, tokens, webAuthn)
	routes.SessionRoutes(auth, db, tokens)
	routes.RoleRoutes(auth, db, tokens)
	routes.UserRoleRoutes(auth, db, tokens)
	routes.PasswordResetRoutes(human, db, publisher, webAuthn.Config.RPOrigins, logger)
	routes.EmailVerificationRoutes(human, db, publisher, webAuthn.Config.RPOrigins, logger)

	return r
}
