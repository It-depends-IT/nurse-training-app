package harness

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const TurnstileToken = "XXXX.DUMMY.TOKEN.XXXX"

const Origin = "https://localhost"

const (
	SeedAdminEmail = "admin@demo-hospital.test"
	SeedNurseEmail = "nurse@demo-hospital.test"
	SeedPassword   = "password123"
)

type Config struct {
	AuthURL                 string
	AuthTurnstileRejectURL  string
	AuthTurnstileOfflineURL string
	CMSURL                  string
	CoursesURL              string
	DocsURL                 string
	MailpitURL              string
	CDNURL                  string
	DatabaseURL             string
	RabbitMQURL             string
	JWTSecret               string
	MetricsURLs             map[string]string
	ComposeProject          string
	ComposeFiles            []string
}

func LoadConfig() Config {
	return Config{
		AuthURL:                 env("NTA_IT_AUTH_URL", "http://localhost:18001"),
		AuthTurnstileRejectURL:  env("NTA_IT_AUTH_TURNSTILE_REJECT_URL", "http://localhost:18004"),
		AuthTurnstileOfflineURL: env("NTA_IT_AUTH_TURNSTILE_OFFLINE_URL", "http://localhost:18005"),
		CMSURL:                  env("NTA_IT_CMS_URL", "http://localhost:18002"),
		CoursesURL:              env("NTA_IT_COURSES_URL", "http://localhost:18003"),
		DocsURL:                 env("NTA_IT_DOCS_URL", "http://localhost:18000"),
		MailpitURL:              env("NTA_IT_MAILPIT_URL", "http://localhost:18025"),
		CDNURL:                  env("NTA_IT_CDN_URL", "http://localhost:19000/nurse-training-cdn"),
		DatabaseURL:             env("NTA_IT_DATABASE_URL", "postgres://nurse:nurse@localhost:15432/nurse_training?sslmode=disable"),
		RabbitMQURL:             env("NTA_IT_RABBITMQ_URL", "amqp://nurse:nurse@localhost:15673/"),
		JWTSecret:               env("NTA_IT_JWT_SECRET", "dev-only-insecure-jwt-secret-change-me"),
		MetricsURLs: map[string]string{
			"auth":         env("NTA_IT_AUTH_METRICS_URL", "http://localhost:19461/metrics"),
			"cms":          env("NTA_IT_CMS_METRICS_URL", "http://localhost:19462/metrics"),
			"courses":      env("NTA_IT_COURSES_METRICS_URL", "http://localhost:19463/metrics"),
			"queue-worker": env("NTA_IT_QUEUE_WORKER_METRICS_URL", "http://localhost:19464/metrics"),
		},
		ComposeProject: os.Getenv("NTA_IT_COMPOSE_PROJECT"),
		ComposeFiles:   filepath.SplitList(os.Getenv("NTA_IT_COMPOSE_FILES")),
	}
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

type Env struct {
	Config
	DB   *pgxpool.Pool
	Mail *Mailpit
	HTTP *http.Client

	adminOnce  sync.Once
	adminToken string
	adminErr   error
}

var (
	shared     *Env
	sharedOnce sync.Once
	sharedErr  error
)

func Setup(timeout time.Duration) (*Env, error) {
	sharedOnce.Do(func() {
		shared, sharedErr = setup(timeout)
	})
	return shared, sharedErr
}

func Get(t testing.TB) *Env {
	t.Helper()
	if shared == nil {
		t.Fatal("harness.Setup was not called from TestMain")
	}
	return shared
}

func setup(timeout time.Duration) (*Env, error) {
	cfg := LoadConfig()
	client := &http.Client{
		Timeout: 60 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	deadline := time.Now().Add(timeout)
	ready := map[string]string{
		"auth":                   cfg.AuthURL + "/healthz",
		"auth-turnstile-reject":  cfg.AuthTurnstileRejectURL + "/healthz",
		"auth-turnstile-offline": cfg.AuthTurnstileOfflineURL + "/healthz",
		"cms":                    cfg.CMSURL + "/healthz",
		"courses":                cfg.CoursesURL + "/healthz",
		"docs":                   cfg.DocsURL + "/healthz",
		"mailpit":                cfg.MailpitURL + "/api/v1/info",
	}
	for name, url := range ready {
		if err := waitFor(client, url, deadline); err != nil {
			return nil, fmt.Errorf("%s is not ready at %s (start the stack with backend/integration/run.sh): %w", name, url, err)
		}
	}

	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	db, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}
	if err := db.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping postgres at %s: %w", cfg.DatabaseURL, err)
	}

	return &Env{
		Config: cfg,
		DB:     db,
		Mail:   &Mailpit{BaseURL: cfg.MailpitURL, HTTP: client},
		HTTP:   client,
	}, nil
}

func waitFor(client *http.Client, url string, deadline time.Time) error {
	var lastErr error
	for time.Now().Before(deadline) {
		res, err := client.Get(url)
		if err == nil {
			_ = res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return nil
			}
			err = fmt.Errorf("status %d", res.StatusCode)
		}
		lastErr = err
		time.Sleep(time.Second)
	}
	return lastErr
}

func Eventually(t testing.TB, timeout time.Duration, what string, check func() error) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		err := check()
		if err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s: still failing after %s: %v", what, timeout, err)
		}
		time.Sleep(250 * time.Millisecond)
	}
}
