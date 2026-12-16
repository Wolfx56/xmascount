// Package auth implements the Keycloak OpenID Connect login flow and the Gin
// middleware protecting the API. The browser uses HttpOnly session cookies
// (BFF pattern): OIDC tokens never reach the front end.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"

	"github.com/Wolfx56/xmascount/internal/config"
	"github.com/Wolfx56/xmascount/internal/store"
)

const (
	// SessionCookie is the HttpOnly cookie holding the opaque session id.
	SessionCookie = "xmascount_session"
	loginCookie   = "xmascount_login"
	loginTTL      = 10 * time.Minute
	userKey       = "xmascount.user"
)

// User is the authenticated identity attached to the Gin context.
type User struct {
	MemberID int64
	Subject  string
	Username string
	Name     string
	Email    string
	IsAdmin  bool
}

// UserFrom returns the authenticated user, or the zero value.
func UserFrom(c *gin.Context) User {
	if v, ok := c.Get(userKey); ok {
		return v.(User)
	}
	return User{}
}

// Options configures Auth.
type Options struct {
	Config config.Config
	Store  *store.Store
	Logger *slog.Logger
	Client *http.Client
	Now    func() time.Time
}

// Auth runs the login flow and authenticates requests.
type Auth struct {
	opts Options

	mu       sync.Mutex
	provider *oidcProvider
	pending  map[string]pendingLogin
}

type oidcProvider struct {
	oauth2     oauth2.Config
	verifier   *oidc.IDTokenVerifier
	endSession string
}

type pendingLogin struct {
	nonce    string
	verifier string
	redirect string
	expires  time.Time
}

// New returns an Auth.
func New(opts Options) *Auth {
	if opts.Logger == nil {
		opts.Logger = slog.New(slog.DiscardHandler)
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Client == nil {
		opts.Client = &http.Client{Timeout: 10 * time.Second}
	}
	opts.Config.BaseURL = strings.TrimRight(opts.Config.BaseURL, "/")
	return &Auth{opts: opts, pending: map[string]pendingLogin{}}
}

// Enabled reports whether authentication is required.
func (a *Auth) Enabled() bool { return a.opts.Config.AuthMode == config.AuthOIDC }

// Config returns a copy of the runtime configuration (safe to read without
// exposing mutable auth state).
func (a *Auth) Config() config.Config { return a.opts.Config }

// Routes registers the browser login endpoints.
func (a *Auth) Routes(r gin.IRouter) {
	g := r.Group("/auth")
	g.GET("/login", a.login)
	g.GET("/callback", a.callback)
	g.POST("/logout", a.logout)
}

// Middleware authenticates the request and stores the user in the context.
func (a *Auth) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !a.Enabled() {
			member, err := a.opts.Store.EnsureDevMember(c.Request.Context())
			if err != nil {
				abort(c, http.StatusInternalServerError, "internal", "Impossible de préparer le mode développement.")
				return
			}
			c.Set(userKey, User{
				MemberID: member.ID, Subject: "dev-mode", Username: "dev",
				Name: member.Name, Email: member.Email, IsAdmin: true,
			})
			c.Next()
			return
		}

		sid, err := c.Cookie(SessionCookie)
		if err != nil || sid == "" {
			abort(c, http.StatusUnauthorized, "unauthenticated", "Connexion requise.")
			return
		}
		sess, err := a.opts.Store.ValidSession(c.Request.Context(), hashID(sid), a.opts.Now())
		if err != nil {
			a.clearCookie(c, SessionCookie, "/")
			abort(c, http.StatusUnauthorized, "unauthenticated", "Session expirée, reconnectez-vous.")
			return
		}
		member, err := a.opts.Store.GetMember(c.Request.Context(), sess.MemberID)
		if err != nil || !member.Active {
			a.clearCookie(c, SessionCookie, "/")
			abort(c, http.StatusUnauthorized, "unauthenticated", "Compte inactif ou introuvable.")
			return
		}
		c.Set(userKey, User{
			MemberID: member.ID, Subject: sess.Subject, Username: sess.Username,
			Name: member.Name, Email: member.Email, IsAdmin: member.IsAdmin(),
		})
		c.Next()
	}
}

// CSRF rejects state-changing browser requests whose Origin does not match
// the configured public base URL. Requests without an Origin header (curl,
// scripts) are allowed: they do not carry the session cookie automatically.
func (a *Auth) CSRF() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}
		origin := c.GetHeader("Origin")
		if origin == "" {
			if c.GetHeader("Sec-Fetch-Site") == "cross-site" {
				abort(c, http.StatusForbidden, "csrf", "Origine de la requête refusée.")
				return
			}
			c.Next()
			return
		}
		if !sameOrigin(origin, a.opts.Config.BaseURL) {
			abort(c, http.StatusForbidden, "csrf", "Origine de la requête refusée.")
			return
		}
		c.Next()
	}
}

// getProvider discovers Keycloak lazily so the server starts even when the
// identity provider is down.
func (a *Auth) getProvider() (*oidcProvider, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.provider != nil {
		return a.provider, nil
	}
	cfg := a.opts.Config.OIDC
	discoveryCtx := oidc.ClientContext(context.Background(), a.opts.Client)
	provider, err := oidc.NewProvider(discoveryCtx, cfg.Issuer)
	if err != nil {
		return nil, fmt.Errorf("OIDC discovery of %s: %w", cfg.Issuer, err)
	}
	var meta struct {
		EndSession string `json:"end_session_endpoint"`
	}
	_ = provider.Claims(&meta)

	a.provider = &oidcProvider{
		oauth2: oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			Endpoint:     provider.Endpoint(),
			RedirectURL:  a.opts.Config.BaseURL + "/auth/callback",
			Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
		},
		verifier:   provider.Verifier(&oidc.Config{ClientID: cfg.ClientID}),
		endSession: meta.EndSession,
	}
	return a.provider, nil
}

func (a *Auth) login(c *gin.Context) {
	redirect := safeRedirect(c.Query("redirect"))
	if !a.Enabled() {
		c.Redirect(http.StatusFound, redirect)
		return
	}
	provider, err := a.getProvider()
	if err != nil {
		a.opts.Logger.Error("login unavailable", "error", err.Error())
		authPage(c, http.StatusBadGateway, "Le service d'authentification est injoignable. Réessayez plus tard.")
		return
	}

	state, nonce, verifier := randomToken(), randomToken(), oauth2.GenerateVerifier()
	now := a.opts.Now()

	a.mu.Lock()
	for key, pending := range a.pending {
		if now.After(pending.expires) {
			delete(a.pending, key)
		}
	}
	a.pending[state] = pendingLogin{
		nonce: nonce, verifier: verifier, redirect: redirect, expires: now.Add(loginTTL),
	}
	a.mu.Unlock()

	a.setCookie(c, loginCookie, state, int(loginTTL.Seconds()), "/auth")
	c.Redirect(http.StatusFound, provider.oauth2.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)))
}

func (a *Auth) callback(c *gin.Context) {
	if !a.Enabled() {
		c.Redirect(http.StatusFound, "/")
		return
	}
	if e := c.Query("error"); e != "" {
		a.opts.Logger.Warn("login refused by the identity provider", "error", e, "description", c.Query("error_description"))
		authPage(c, http.StatusUnauthorized, "La connexion a été refusée par Keycloak.")
		return
	}

	state := c.Query("state")
	cookieState, _ := c.Cookie(loginCookie)
	a.clearCookie(c, loginCookie, "/auth")

	a.mu.Lock()
	pending, ok := a.pending[state]
	delete(a.pending, state)
	a.mu.Unlock()
	if state == "" || !ok || cookieState != state || a.opts.Now().After(pending.expires) {
		authPage(c, http.StatusBadRequest, "Session de connexion invalide ou expirée. Reconnectez-vous.")
		return
	}

	ctx := oidc.ClientContext(c.Request.Context(), a.opts.Client)
	provider, err := a.getProvider()
	if err != nil {
		authPage(c, http.StatusBadGateway, "Le service d'authentification est injoignable.")
		return
	}
	token, err := provider.oauth2.Exchange(ctx, c.Query("code"), oauth2.VerifierOption(pending.verifier))
	if err != nil {
		a.opts.Logger.Warn("OIDC code exchange failed", "error", err.Error())
		authPage(c, http.StatusUnauthorized, "Échec de la connexion.")
		return
	}
	rawID, _ := token.Extra("id_token").(string)
	idToken, err := provider.verifier.Verify(ctx, rawID)
	if err != nil || idToken.Nonce != pending.nonce {
		a.opts.Logger.Warn("invalid ID token", "error", fmt.Sprint(err))
		authPage(c, http.StatusUnauthorized, "Jeton d'identité invalide.")
		return
	}

	var claims struct {
		PreferredUsername string `json:"preferred_username"`
		Name              string `json:"name"`
		Email             string `json:"email"`
		RealmAccess       struct {
			Roles []string `json:"roles"`
		} `json:"realm_access"`
	}
	if err := idToken.Claims(&claims); err != nil {
		authPage(c, http.StatusUnauthorized, "Identité incomplète.")
		return
	}
	username := firstNonEmpty(claims.PreferredUsername, claims.Email, idToken.Subject)
	isAdmin := contains(claims.RealmAccess.Roles, a.opts.Config.OIDC.AdminRole)

	member, err := a.opts.Store.UpsertLoginMember(ctx, store.LoginIdentity{
		Subject: idToken.Subject, Username: username, Name: claims.Name,
		Email: claims.Email, Admin: isAdmin,
	})
	if err != nil {
		if errors.Is(err, store.ErrInactive) {
			authPage(c, http.StatusForbidden, "Ce compte a été désactivé par un administrateur.")
			return
		}
		a.opts.Logger.Error("upserting member failed", "error", err.Error())
		authPage(c, http.StatusInternalServerError, "Erreur interne lors de la connexion.")
		return
	}

	sid := randomToken()
	now := a.opts.Now()
	if err := a.opts.Store.CreateSession(ctx, store.Session{
		IDHash: hashID(sid), MemberID: member.ID, Subject: idToken.Subject,
		Username: username, Name: member.Name, Email: member.Email,
		CreatedAt: now, ExpiresAt: now.Add(a.opts.Config.SessionTTL),
	}); err != nil {
		a.opts.Logger.Error("creating session failed", "error", err.Error())
		authPage(c, http.StatusInternalServerError, "Erreur interne lors de la connexion.")
		return
	}
	_ = a.opts.Store.DeleteExpiredSessions(ctx)

	a.setCookie(c, SessionCookie, sid, int(a.opts.Config.SessionTTL.Seconds()), "/")
	a.opts.Logger.Info("user logged in", "user", username, "member_id", member.ID, "admin", member.IsAdmin())
	c.Redirect(http.StatusFound, pending.redirect)
}

func (a *Auth) logout(c *gin.Context) {
	if sid, err := c.Cookie(SessionCookie); err == nil && sid != "" {
		_ = a.opts.Store.DeleteSession(c.Request.Context(), hashID(sid))
	}
	a.clearCookie(c, SessionCookie, "/")

	redirect := "/"
	if a.Enabled() {
		if provider, err := a.getProvider(); err == nil && provider.endSession != "" {
			query := url.Values{
				"client_id":                {a.opts.Config.OIDC.ClientID},
				"post_logout_redirect_uri": {a.opts.Config.BaseURL + "/"},
			}
			redirect = provider.endSession + "?" + query.Encode()
		}
	}
	c.JSON(http.StatusOK, gin.H{"redirect": redirect})
}

func (a *Auth) setCookie(c *gin.Context, name, value string, maxAge int, path string) {
	secure := strings.HasPrefix(a.opts.Config.BaseURL, "https://")
	http.SetCookie(c.Writer, &http.Cookie{ // #nosec G124 -- Secure is derived from the HTTPS base URL; HttpOnly and SameSite are set explicitly.
		Name: name, Value: value, Path: path, MaxAge: maxAge,
		HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
	})
}

func (a *Auth) clearCookie(c *gin.Context, name, path string) {
	a.setCookie(c, name, "", -1, path)
}

func abort(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}

func authPage(c *gin.Context, status int, message string) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(status, `<!doctype html><html lang="fr"><meta charset="utf-8"><title>Xmascount — connexion</title>`+
		`<body style="font-family:system-ui;max-width:32rem;margin:4rem auto;padding:0 16px;background:#FBF7EF;color:#2B1B17">`+
		`<h1 style="color:#9E1B32">Xmascount</h1><p>%s</p><p><a style="color:#9E1B32" href="/auth/login">Se reconnecter</a></p></body></html>`, message)
}

func randomToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func hashID(id string) string {
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:])
}

func safeRedirect(path string) string {
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || strings.HasPrefix(path, "/\\") {
		return "/"
	}
	return path
}

func sameOrigin(origin, baseURL string) bool {
	o, err := url.Parse(origin)
	if err != nil {
		return false
	}
	b, err := url.Parse(baseURL)
	if err != nil {
		return false
	}
	return strings.EqualFold(o.Scheme, b.Scheme) && strings.EqualFold(o.Host, b.Host)
}

func contains(values []string, want string) bool {
	if want == "" {
		return false
	}
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
