package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string

	WebAuthnRPID    string
	WebAuthnOrigins []string

	TurnstileSecretKey string

	RabbitMQURL string
	SMTP        SMTPConfig
	S3          S3Config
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
		Port:        env.get("PORT"),
		DatabaseURL: env.get("DATABASE_URL"),
		JWTSecret:   env.get("JWT_SECRET"),

		WebAuthnRPID: env.get("WEBAUTHN_RP_ID"),

		TurnstileSecretKey: env.get("TURNSTILE_SECRET_KEY"),

		RabbitMQURL: env.get("RABBITMQ_URL"),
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
	}
	webAuthnOrigins := env.get("WEBAUTHN_RP_ORIGINS")
	smtpPort := env.get("SMTP_PORT")
	s3UsePathStyle := env.get("S3_USE_PATH_STYLE")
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
