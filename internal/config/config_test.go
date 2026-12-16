package config

import (
	"strings"
	"testing"
)

func TestLoadTrustedProxies(t *testing.T) {
	t.Setenv("XMAS_AUTH_MODE", AuthNone)
	t.Setenv("XMAS_TRUSTED_PROXIES", "10.0.0.1, 192.168.0.0/24")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(cfg.TrustedProxies) != 2 || cfg.TrustedProxies[0] != "10.0.0.1" || cfg.TrustedProxies[1] != "192.168.0.0/24" {
		t.Fatalf("TrustedProxies = %#v", cfg.TrustedProxies)
	}
}

func TestLoadRejectsInvalidTrustedProxy(t *testing.T) {
	t.Setenv("XMAS_AUTH_MODE", AuthNone)
	t.Setenv("XMAS_TRUSTED_PROXIES", "not-an-ip")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "XMAS_TRUSTED_PROXIES") {
		t.Fatalf("Load() error = %v, want XMAS_TRUSTED_PROXIES error", err)
	}
}

func TestLoadRejectsDevSecretOnPublicBaseURL(t *testing.T) {
	t.Setenv("XMAS_AUTH_MODE", AuthOIDC)
	t.Setenv("XMAS_BASE_URL", "https://xmascount.example.com")
	t.Setenv("XMAS_OIDC_ISSUER", "https://keycloak.example.com/realms/XMASCOUNT")
	t.Setenv("XMAS_OIDC_CLIENT_ID", "xmascount-web")
	t.Setenv("XMAS_OIDC_CLIENT_SECRET", "dev-xmascount-secret")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "development secret") {
		t.Fatalf("Load() error = %v, want development secret error", err)
	}
}

func TestLoadAllowsDevSecretOnLocalhost(t *testing.T) {
	t.Setenv("XMAS_AUTH_MODE", AuthOIDC)
	t.Setenv("XMAS_BASE_URL", "http://localhost:5173")
	t.Setenv("XMAS_OIDC_ISSUER", "http://localhost:8081/realms/XMASCOUNT")
	t.Setenv("XMAS_OIDC_CLIENT_ID", "xmascount-web")
	t.Setenv("XMAS_OIDC_CLIENT_SECRET", "dev-xmascount-secret")

	if _, err := Load(); err != nil {
		t.Fatalf("Load() error = %v", err)
	}
}
