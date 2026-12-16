// Package config loads the application configuration from environment
// variables. Development values live in .env.example.
package config

import (
	"fmt"
	"net"
	"net/url"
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
	// TrustedProxies lists reverse-proxy IPs or CIDRs allowed to set
	// X-Forwarded-For. Empty means no proxy is trusted and ClientIP uses
	// the TCP peer address.
	TrustedProxies []string
}

// devClientSecret is the public development Keycloak secret. It must never be
// used when the application is served on a non-local base URL.
const devClientSecret = "dev-xmascount-secret" // #nosec G101 -- public development-only Keycloak secret, rejected on non-local URLs.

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
	if raw := env("XMAS_TRUSTED_PROXIES", ""); raw != "" {
		for _, entry := range strings.Split(raw, ",") {
			entry = strings.TrimSpace(entry)
			if entry == "" {
				continue
			}
			if net.ParseIP(entry) == nil {
				if _, _, err := net.ParseCIDR(entry); err != nil {
					return cfg, fmt.Errorf("XMAS_TRUSTED_PROXIES: invalid IP or CIDR %q", entry)
				}
			}
			cfg.TrustedProxies = append(cfg.TrustedProxies, entry)
		}
	}
	switch cfg.AuthMode {
	case AuthNone:
	case AuthOIDC:
		if cfg.OIDC.Issuer == "" || cfg.OIDC.ClientID == "" || cfg.OIDC.ClientSecret == "" {
			return cfg, fmt.Errorf("XMAS_OIDC_ISSUER, XMAS_OIDC_CLIENT_ID and XMAS_OIDC_CLIENT_SECRET are required when XMAS_AUTH_MODE=oidc")
		}
		if cfg.OIDC.ClientSecret == devClientSecret && !isLocalBaseURL(cfg.BaseURL) {
			return cfg, fmt.Errorf("XMAS_OIDC_CLIENT_SECRET: the development secret is not allowed with a non-local XMAS_BASE_URL")
		}
	default:
		return cfg, fmt.Errorf("XMAS_AUTH_MODE: %q is not supported (use %q or %q)", cfg.AuthMode, AuthNone, AuthOIDC)
	}
	return cfg, nil
}

// isLocalBaseURL reports whether the base URL points to the loopback interface
// (localhost, 127.0.0.0/8 or ::1), where the public development secret is
// tolerated.
func isLocalBaseURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := u.Hostname()
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
