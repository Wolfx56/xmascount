// Package httpapi wires the Gin routes: JSON API, Keycloak auth endpoints and
// the embedded single-page application.
package httpapi

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Wolfx56/xmascount/internal/auth"
	"github.com/Wolfx56/xmascount/internal/domain"
	"github.com/Wolfx56/xmascount/internal/store"
	"github.com/Wolfx56/xmascount/internal/version"
	"github.com/Wolfx56/xmascount/web"
)

// New builds the HTTP router.
func New(st *store.Store, a *auth.Auth, logger *slog.Logger) *gin.Engine {
	r := gin.New()
	// Only trust X-Forwarded-For from explicitly configured reverse proxies;
	// the zero value trusts none.
	if err := r.SetTrustedProxies(a.Config().TrustedProxies); err != nil {
		// Config validation already parsed the entries, so this is defensive.
		logger.Error("invalid trusted proxies, ignoring X-Forwarded-For", "error", err.Error())
		_ = r.SetTrustedProxies(nil)
	}
	r.Use(gin.Recovery(), requestLogger(logger), securityHeaders(a.Config().BaseURL), authRateLimit(), a.CSRF())

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/api/v1/version", versionHandler(version.Version))
	a.Routes(r)

	api := r.Group("/api/v1")
	api.Use(a.Middleware())
	api.GET("/me", meHandler(st))

	members := api.Group("/members")
	members.GET("", listMembers(st))
	members.POST("", requireAdmin(), createMember(st, logger))
	members.PATCH("/:id", requireAdmin(), updateMember(st, logger))
	members.DELETE("/:id", requireAdmin(), archiveMember(st, logger))

	gifts := api.Group("/gifts")
	gifts.GET("", listExpenses(st, domain.KindGift, "gifts"))
	gifts.POST("", createExpense(st, logger, domain.KindGift))
	gifts.PATCH("/:id", updateExpense(st, logger, domain.KindGift))
	gifts.DELETE("/:id", deleteExpense(st, logger, domain.KindGift))

	expenses := api.Group("/expenses")
	expenses.GET("", listExpenses(st, domain.KindExtra, "expenses"))
	expenses.POST("", createExpense(st, logger, domain.KindExtra))
	expenses.PATCH("/:id", updateExpense(st, logger, domain.KindExtra))
	expenses.DELETE("/:id", deleteExpense(st, logger, domain.KindExtra))

	giftIdeas := api.Group("/gift-ideas")
	giftIdeas.GET("", listGiftIdeas(st))
	giftIdeas.POST("", createGiftIdea(st, logger))
	giftIdeas.PATCH("/:id", updateGiftIdea(st, logger))
	giftIdeas.DELETE("/:id", deleteGiftIdea(st, logger))

	api.GET("/recap", recapHandler(st))

	reimbursements := api.Group("/reimbursements")
	reimbursements.POST("", createReimbursement(st, logger))
	reimbursements.DELETE("/:id", deleteReimbursement(st, logger))

	mealDays := api.Group("/meal-days")
	mealDays.GET("", listMealDays(st))
	mealDays.POST("", createMealDay(st, logger))
	mealDays.PATCH("/:id", updateMealDay(st, logger))
	mealDays.DELETE("/:id", deleteMealDay(st, logger))
	mealDays.PATCH("/:id/move", moveMealDay(st, logger))
	mealDays.POST("/:id/meals", createMeal(st, logger))

	meals := api.Group("/meals")
	meals.PATCH("/:id", updateMeal(st, logger))
	meals.DELETE("/:id", deleteMeal(st, logger))
	meals.PATCH("/:id/move", moveMeal(st, logger))
	meals.POST("/:id/items", createMealItem(st, logger))

	mealItems := api.Group("/meal-items")
	mealItems.PATCH("/:id", updateMealItem(st, logger))
	mealItems.DELETE("/:id", deleteMealItem(st, logger))
	mealItems.PATCH("/:id/move", moveMealItem(st, logger))

	ui := web.Handler()
	r.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if path == "/api" || strings.HasPrefix(path, "/api/") || path == "/auth" || strings.HasPrefix(path, "/auth/") {
			fail(c, http.StatusNotFound, "not_found", "Ressource introuvable.")
			return
		}
		// Gin pre-sets the response status to 404 before calling NoRoute.
		// Reset it so the SPA fallback serves index.html with a 200.
		c.Status(http.StatusOK)
		ui.ServeHTTP(c.Writer, c.Request)
	})
	return r
}

func requireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !auth.UserFrom(c).IsAdmin {
			fail(c, http.StatusForbidden, "forbidden", "Action réservée aux administrateurs.")
			return
		}
		c.Next()
	}
}

func requestLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		path := c.Request.URL.Path
		level := slog.LevelInfo
		if path == "/healthz" {
			level = slog.LevelDebug
		}
		logger.Log(c.Request.Context(), level, "http request",
			"method", c.Request.Method,
			"path", path,
			"status", c.Writer.Status(),
			"duration", time.Since(start).String(),
			"ip", c.ClientIP(),
		)
	}
}

const contentSecurityPolicy = "default-src 'self'; " +
	"script-src 'self'; " +
	"style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data:; " +
	"font-src 'self'; " +
	"connect-src 'self'; " +
	"object-src 'none'; " +
	"base-uri 'self'; " +
	"frame-ancestors 'none'; " +
	"form-action 'self'"

func securityHeaders(baseURL string) gin.HandlerFunc {
	https := strings.HasPrefix(baseURL, "https://")
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "same-origin")
		c.Header("Content-Security-Policy", contentSecurityPolicy)
		c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
		if https {
			c.Header("Strict-Transport-Security", "max-age=31536000")
		}
		c.Next()
	}
}
