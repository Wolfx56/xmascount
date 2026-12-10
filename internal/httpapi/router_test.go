package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Wolfx56/xmascount/internal/auth"
	"github.com/Wolfx56/xmascount/internal/config"
	"github.com/Wolfx56/xmascount/internal/store"
)

func newTestRouter(t *testing.T) (*gin.Engine, *store.Store) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	st, err := store.Open(filepath.Join(t.TempDir(), "api.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if _, err := st.EnsureDevMember(context.Background()); err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{
		BaseURL:    "http://localhost:5173",
		AuthMode:   config.AuthNone,
		SessionTTL: time.Hour,
	}
	authService := auth.New(auth.Options{Config: cfg, Store: st})
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(st, authService, logger), st
}

func performJSON(t *testing.T, r http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestMeAndMembers(t *testing.T) {
	r, _ := newTestRouter(t)

	rec := performJSON(t, r, http.MethodGet, "/api/v1/me", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /me status = %d body=%s", rec.Code, rec.Body.String())
	}
	var me struct {
		IsAdmin bool `json:"isAdmin"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &me); err != nil || !me.IsAdmin {
		t.Fatalf("GET /me = %s (%v)", rec.Body.String(), err)
	}

	rec = performJSON(t, r, http.MethodPost, "/api/v1/members", map[string]any{
		"name": "Bob", "email": "bob@example.com", "role": "member", "color": "#14532D",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /members status = %d body=%s", rec.Code, rec.Body.String())
	}
	var bob struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &bob); err != nil || bob.ID == 0 {
		t.Fatalf("POST /members = %s (%v)", rec.Body.String(), err)
	}

	rec = performJSON(t, r, http.MethodGet, "/api/v1/members", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /members status = %d", rec.Code)
	}

	// The dev member is the only admin: archiving it must be refused.
	rec = performJSON(t, r, http.MethodDelete, "/api/v1/members/1", nil)
	if rec.Code != http.StatusConflict {
		t.Fatalf("DELETE last admin status = %d body=%s", rec.Code, rec.Body.String())
	}

	rec = performJSON(t, r, http.MethodDelete, "/api/v1/members/2", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE member status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestMemberValidation(t *testing.T) {
	r, _ := newTestRouter(t)

	rec := performJSON(t, r, http.MethodPost, "/api/v1/members", map[string]any{"name": "  "})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty name status = %d", rec.Code)
	}

	rec = performJSON(t, r, http.MethodPost, "/api/v1/members", map[string]any{
		"name": "Bob", "email": "not-an-email",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid email status = %d", rec.Code)
	}

	rec = performJSON(t, r, http.MethodPost, "/api/v1/members", map[string]any{
		"name": "Bob", "color": "red",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid color status = %d", rec.Code)
	}
}

func TestUnknownAPIReturnsJSON(t *testing.T) {
	r, _ := newTestRouter(t)
	rec := performJSON(t, r, http.MethodGet, "/api/v1/unknown", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct == "" || ct[:16] != "application/json" {
		t.Fatalf("content type = %q", ct)
	}
}

func TestVersionRoute(t *testing.T) {
	r, _ := newTestRouter(t)
	rec := performJSON(t, r, http.MethodGet, "/api/v1/version", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /version status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Version == "" {
		t.Fatalf("GET /version = %s (%v)", rec.Body.String(), err)
	}
}
