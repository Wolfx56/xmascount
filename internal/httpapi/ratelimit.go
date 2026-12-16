package httpapi

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// authRateLimit is the sustained request rate per client IP on /auth/* and
// the burst allowed before throttling kicks in.
const (
	authRatePerSecond = 1.0
	authRateBurst     = 30
)

type rateBucket struct {
	tokens float64
	last   time.Time
}

// authRateLimiter throttles /auth/* per client IP to slow down brute-force
// and login-flow flooding. It is an in-memory token bucket, which is enough
// for the single-instance design of the application.
type authRateLimiter struct {
	mu      sync.Mutex
	now     func() time.Time
	buckets map[string]*rateBucket
	rate    float64
	burst   float64
}

func newAuthRateLimiter(rate, burst float64) *authRateLimiter {
	return &authRateLimiter{
		now:     time.Now,
		buckets: make(map[string]*rateBucket),
		rate:    rate,
		burst:   burst,
	}
}

func (l *authRateLimiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	bucket, ok := l.buckets[ip]
	if !ok {
		// Bound memory under a flood of distinct source addresses.
		if len(l.buckets) > 10000 {
			for key, value := range l.buckets {
				if now.Sub(value.last) > time.Minute {
					delete(l.buckets, key)
				}
			}
		}
		bucket = &rateBucket{tokens: l.burst, last: now}
		l.buckets[ip] = bucket
	}

	elapsed := now.Sub(bucket.last).Seconds()
	if elapsed > 0 {
		bucket.tokens += elapsed * l.rate
		if bucket.tokens > l.burst {
			bucket.tokens = l.burst
		}
		bucket.last = now
	}
	if bucket.tokens < 1 {
		return false
	}
	bucket.tokens--
	return true
}

// authRateLimit applies the limiter only to the browser authentication
// endpoints.
func authRateLimit() gin.HandlerFunc {
	limiter := newAuthRateLimiter(authRatePerSecond, authRateBurst)
	return func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/auth/") && !limiter.allow(c.ClientIP()) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": gin.H{"code": "rate_limited", "message": "Trop de tentatives, réessayez dans un instant."},
			})
			return
		}
		c.Next()
	}
}
