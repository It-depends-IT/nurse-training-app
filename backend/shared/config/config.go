package config

import (
	"backend/shared/audit"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	MetricsPort      string
	DatabaseURL      string
	DatabaseHost     string
	DatabaseReadHost string
	JWTSecret        string

	WebAuthnRPID    string
	WebAuthnOrigins []string

	TurnstileSecretKey string

	RabbitMQURL string
	ValkeyURL   string
	SMTP        SMTPConfig
	S3          S3Config
	CDN         CDNConfig

	FrontendURL string

	CourseReminderCheckInterval time.Duration

	AuditLogRetentionMonths int
}

type S3Config struct {
	Endpoint        string
	PublicEndpoint  string
	Region          string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	UsePathStyle    bool
}

type CDNConfig struct {
	S3              S3Config
	PublicURL       string
	SetPublicPolicy bool
}

type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	TLS      string
}

func Load() (Config, error) {
	_ = godotenv.Load(".env", "../../.env")

	var env envReader
	cfg := Config{
		Port:             env.get("PORT"),
		MetricsPort:      env.get("METRICS_PORT"),
		DatabaseURL:      env.get("DATABASE_URL"),
		DatabaseHost:     env.get("DATABASE_HOST"),
		DatabaseReadHost: env.get("DATABASE_READ_HOST"),
		JWTSecret:        env.get("JWT_SECRET"),

		WebAuthnRPID: env.get("WEBAUTHN_RP_ID"),

		TurnstileSecretKey: env.get("TURNSTILE_SECRET_KEY"),

		RabbitMQURL: env.get("RABBITMQ_URL"),
		ValkeyURL:   env.get("VALKEY_URL"),
		SMTP: SMTPConfig{
			Host:     env.get("SMTP_HOST"),
			Username: env.get("SMTP_USERNAME"),
			Password: env.get("SMTP_PASSWORD"),
			From:     env.get("SMTP_FROM"),
			TLS:      env.get("SMTP_TLS"),
		},
		S3: S3Config{
			Endpoint:        env.get("S3_ENDPOINT"),
			PublicEndpoint:  env.get("S3_PUBLIC_ENDPOINT"),
			Region:          env.get("S3_REGION"),
			Bucket:          env.get("S3_BUCKET"),
			AccessKeyID:     env.get("S3_ACCESS_KEY_ID"),
			SecretAccessKey: env.get("S3_SECRET_ACCESS_KEY"),
		},
		CDN: CDNConfig{
			S3: S3Config{
				Endpoint:        env.get("CDN_S3_ENDPOINT"),
				Region:          env.get("CDN_S3_REGION"),
				Bucket:          env.get("CDN_S3_BUCKET"),
				AccessKeyID:     env.get("CDN_S3_ACCESS_KEY_ID"),
				SecretAccessKey: env.get("CDN_S3_SECRET_ACCESS_KEY"),
			},
			PublicURL: strings.TrimRight(env.get("CDN_PUBLIC_URL"), "/"),
		},
		FrontendURL: env.get("FRONTEND_URL"),
	}
	webAuthnOrigins := env.get("WEBAUTHN_RP_ORIGINS")
	smtpPort := env.get("SMTP_PORT")
	s3UsePathStyle := env.get("S3_USE_PATH_STYLE")
	cdnUsePathStyle := env.get("CDN_S3_USE_PATH_STYLE")
	cdnSetPublicPolicy := env.get("CDN_S3_SET_PUBLIC_POLICY")
	reminderCheckInterval := env.get("COURSE_REMINDER_CHECK_INTERVAL")
	auditLogRetention := env.get("AUDIT_LOG_RETENTION_MONTHS")
	if env.err != nil {
		return cfg, env.err
	}

	for _, origin := range strings.Split(webAuthnOrigins, ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			cfg.WebAuthnOrigins = append(cfg.WebAuthnOrigins, origin)
		}
	}

	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.MetricsPort == "" {
		cfg.MetricsPort = "9464"
	}
	if cfg.WebAuthnRPID == "" {
		cfg.WebAuthnRPID = "localhost"
	}
	if len(cfg.WebAuthnOrigins) == 0 {
		cfg.WebAuthnOrigins = []string{"https://localhost"}
	}
	if cfg.DatabaseURL == "" {
		return cfg, fmt.Errorf("DATABASE_URL or DATABASE_URL_FILE is not set")
	}

	cfg.SMTP.Port = 587
	if raw := smtpPort; raw != "" {
		port, err := strconv.Atoi(raw)
		if err != nil {
			return cfg, fmt.Errorf("SMTP_PORT is not a number: %w", err)
		}
		cfg.SMTP.Port = port
	}
	switch cfg.SMTP.TLS {
	case "":
		cfg.SMTP.TLS = "starttls"
	case "starttls", "tls", "none":
	default:
		return cfg, fmt.Errorf("SMTP_TLS must be starttls, tls or none, got %q", cfg.SMTP.TLS)
	}

	if cfg.S3.Region == "" {
		cfg.S3.Region = "us-east-1"
	}
	if raw := s3UsePathStyle; raw != "" {
		usePathStyle, err := strconv.ParseBool(raw)
		if err != nil {
			return cfg, fmt.Errorf("S3_USE_PATH_STYLE is not a boolean: %w", err)
		}
		cfg.S3.UsePathStyle = usePathStyle
	}

	// The CDN bucket usually sits on the same server as the storage bucket, so
	// whatever isn't set for it is taken from S3_*.
	cdn := &cfg.CDN.S3
	if cdn.Endpoint == "" {
		cdn.Endpoint = cfg.S3.Endpoint
	}
	if cdn.Region == "" {
		cdn.Region = cfg.S3.Region
	}
	if cdn.AccessKeyID == "" && cdn.SecretAccessKey == "" {
		cdn.AccessKeyID = cfg.S3.AccessKeyID
		cdn.SecretAccessKey = cfg.S3.SecretAccessKey
	}
	cdn.UsePathStyle = cfg.S3.UsePathStyle
	if raw := cdnUsePathStyle; raw != "" {
		usePathStyle, err := strconv.ParseBool(raw)
		if err != nil {
			return cfg, fmt.Errorf("CDN_S3_USE_PATH_STYLE is not a boolean: %w", err)
		}
		cdn.UsePathStyle = usePathStyle
	}
	if raw := cdnSetPublicPolicy; raw != "" {
		setPolicy, err := strconv.ParseBool(raw)
		if err != nil {
			return cfg, fmt.Errorf("CDN_S3_SET_PUBLIC_POLICY is not a boolean: %w", err)
		}
		cfg.CDN.SetPublicPolicy = setPolicy
	}

	if cfg.FrontendURL != "" {
		link, err := url.Parse(cfg.FrontendURL)
		if err != nil || (link.Scheme != "http" && link.Scheme != "https") || link.Host == "" {
			return cfg, fmt.Errorf("FRONTEND_URL must be an http or https URL, got %q", cfg.FrontendURL)
		}
	}

	cfg.CourseReminderCheckInterval = 5 * time.Minute
	if raw := reminderCheckInterval; raw != "" {
		interval, err := time.ParseDuration(raw)
		if err != nil || interval <= 0 {
			return cfg, fmt.Errorf("COURSE_REMINDER_CHECK_INTERVAL must be a positive duration, like 5m, got %q", raw)
		}
		cfg.CourseReminderCheckInterval = interval
	}

	if raw := auditLogRetention; raw != "" {
		months, err := strconv.Atoi(raw)
		if err != nil || months < audit.MinRetentionMonths || months > audit.MaxRetentionMonths {
			return cfg, fmt.Errorf("AUDIT_LOG_RETENTION_MONTHS must be a whole number of months from %d to %d, or empty to keep audit logs forever, got %q",
				audit.MinRetentionMonths, audit.MaxRetentionMonths, raw)
		}
		cfg.AuditLogRetentionMonths = months
	}

	return cfg, nil
}

type envReader struct {
	err error
}

func (e *envReader) get(name string) string {
	path := os.Getenv(name + "_FILE")
	if path == "" {
		return os.Getenv(name)
	}
	if _, ok := os.LookupEnv(name); ok {
		e.fail(fmt.Errorf("%s and %s_FILE are both set", name, name))
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		e.fail(fmt.Errorf("reading %s_FILE: %w", name, err))
		return ""
	}
	return strings.TrimRight(string(data), "\r\n")
}

func (e *envReader) fail(err error) {
	if e.err == nil {
		e.err = err
	}
}
