package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string

	// WebAuthnRPID is the domain passkeys are bound to, e.g. "example.com".
	WebAuthnRPID string
	// WebAuthnOrigins are the origins passkey ceremonies may come from, e.g.
	// "https://example.com".
	WebAuthnOrigins []string
}

func Load() (Config, error) {
	_ = godotenv.Load(".env", "../../.env")

	cfg := Config{
		Port:        os.Getenv("PORT"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),

		WebAuthnRPID: os.Getenv("WEBAUTHN_RP_ID"),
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

	return cfg, nil
}
