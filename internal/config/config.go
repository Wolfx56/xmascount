// Package config loads the application configuration from environment
// variables. Development values live in .env.example.
package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Authentication modes.
const (
	AuthNone = "none"
	AuthOIDC = "oidc"
)

// Config is the complete runtime configuration.
type Config struct {
	Addr       string
	DBPath     string
	BaseURL    string
	AuthMode   string
	SessionTTL time.Duration
	OIDC       OIDC
}

// OIDC configures the Keycloak / OpenID Connect client.
type OIDC struct {
	Issuer       string
	ClientID     string
	ClientSecret string
	AdminRole    string
}

// Load reads and validates the configuration from the environment.
func Load() (Config, error) {
	cfg := Config{
		Addr:       env("XMAS_ADDR", ":8080"),
		DBPath:     env("XMAS_DB", "./data/xmascount.db"),
		BaseURL:    strings.TrimRight(env("XMAS_BASE_URL", "http://localhost:8080"), "/"),
		AuthMode:   strings.ToLower(env("XMAS_AUTH_MODE", AuthOIDC)),
		SessionTTL: 12 * time.Hour,
		OIDC: OIDC{
			Issuer:       strings.TrimRight(env("XMAS_OIDC_ISSUER", ""), "/"),
			ClientID:     env("XMAS_OIDC_CLIENT_ID", ""),
			ClientSecret: env("XMAS_OIDC_CLIENT_SECRET", ""),
			AdminRole:    env("XMAS_OIDC_ADMIN_ROLE", "xmascount-admin"),
		},
	}

	if raw := env("XMAS_SESSION_TTL", ""); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return cfg, fmt.Errorf("XMAS_SESSION_TTL: invalid duration %q", raw)
		}
		if d <= 0 {
			return cfg, fmt.Errorf("XMAS_SESSION_TTL: must be positive")
		}
		cfg.SessionTTL = d
	}

	if cfg.BaseURL == "" {
		return cfg, fmt.Errorf("XMAS_BASE_URL: must not be empty")
	}
	switch cfg.AuthMode {
	case AuthNone:
	case AuthOIDC:
		if cfg.OIDC.Issuer == "" || cfg.OIDC.ClientID == "" || cfg.OIDC.ClientSecret == "" {
			return cfg, fmt.Errorf("XMAS_OIDC_ISSUER, XMAS_OIDC_CLIENT_ID and XMAS_OIDC_CLIENT_SECRET are required when XMAS_AUTH_MODE=oidc")
		}
	default:
		return cfg, fmt.Errorf("XMAS_AUTH_MODE: %q is not supported (use %q or %q)", cfg.AuthMode, AuthNone, AuthOIDC)
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
