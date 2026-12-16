package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestSecurityHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)

	for _, tc := range []struct {
		name     string
		baseURL  string
		wantHSTS bool
	}{
		{name: "http", baseURL: "http://localhost:8080"},
		{name: "https", baseURL: "https://xmascount.example.com", wantHSTS: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.Use(securityHeaders(tc.baseURL))
			r.GET("/", func(c *gin.Context) { c.Status(http.StatusNoContent) })

			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

			if got := rec.Header().Get("Content-Security-Policy"); !strings.Contains(got, "default-src 'self'") || !strings.Contains(got, "frame-ancestors 'none'") {
				t.Errorf("Content-Security-Policy = %q", got)
			}
			if got := rec.Header().Get("Permissions-Policy"); got == "" {
				t.Error("Permissions-Policy is empty")
			}
			hsts := rec.Header().Get("Strict-Transport-Security")
			if tc.wantHSTS && hsts == "" {
				t.Error("Strict-Transport-Security missing for https base URL")
			}
			if !tc.wantHSTS && hsts != "" {
				t.Errorf("Strict-Transport-Security = %q for http base URL", hsts)
			}
		})
	}
}

func TestAuthRateLimiter(t *testing.T) {
	now := time.Unix(0, 0)
	limiter := newAuthRateLimiter(1, 2)
	limiter.now = func() time.Time { return now }

	first := limiter.allow("192.0.2.1")
	second := limiter.allow("192.0.2.1")
	if !first || !second {
		t.Fatal("burst requests should be allowed")
	}
	if limiter.allow("192.0.2.1") {
		t.Fatal("request beyond burst should be throttled")
	}
	if !limiter.allow("192.0.2.2") {
		t.Fatal("another IP should have its own bucket")
	}

	now = now.Add(time.Second)
	if !limiter.allow("192.0.2.1") {
		t.Fatal("bucket should refill after one second")
	}
}
