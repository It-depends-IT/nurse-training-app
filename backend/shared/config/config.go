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

	RabbitMQURL string
	SMTP        SMTPConfig
	S3          S3Config
}

type S3Config struct {
	Endpoint        string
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

	cfg := Config{
		Port:        os.Getenv("PORT"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),

		WebAuthnRPID: os.Getenv("WEBAUTHN_RP_ID"),

		RabbitMQURL: os.Getenv("RABBITMQ_URL"),
		SMTP: SMTPConfig{
			Host:     os.Getenv("SMTP_HOST"),
			Username: os.Getenv("SMTP_USERNAME"),
			Password: os.Getenv("SMTP_PASSWORD"),
			From:     os.Getenv("SMTP_FROM"),
			TLS:      os.Getenv("SMTP_TLS"),
		},
		S3: S3Config{
			Endpoint:        os.Getenv("S3_ENDPOINT"),
			Region:          os.Getenv("S3_REGION"),
			Bucket:          os.Getenv("S3_BUCKET"),
			AccessKeyID:     os.Getenv("S3_ACCESS_KEY_ID"),
			SecretAccessKey: os.Getenv("S3_SECRET_ACCESS_KEY"),
		},
	}

	for _, origin := range strings.Split(os.Getenv("WEBAUTHN_RP_ORIGINS"), ",") {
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
		return cfg, fmt.Errorf("DATABASE_URL is not set")
	}

	cfg.SMTP.Port = 587
	if raw := os.Getenv("SMTP_PORT"); raw != "" {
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
	if raw := os.Getenv("S3_USE_PATH_STYLE"); raw != "" {
		usePathStyle, err := strconv.ParseBool(raw)
		if err != nil {
			return cfg, fmt.Errorf("S3_USE_PATH_STYLE is not a boolean: %w", err)
		}
		cfg.S3.UsePathStyle = usePathStyle
	}

	return cfg, nil
}
