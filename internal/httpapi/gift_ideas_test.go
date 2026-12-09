package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestGiftIdeasCRUD(t *testing.T) {
	r, _ := newTestRouter(t)

	rec := performJSON(t, r, http.MethodPost, "/api/v1/gift-ideas", map[string]any{
		"title": "Rallonge de chantier",
		"url":   "https://example.com/rallonge",
		"notes": "25 m avec enrouleur",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create idea: %d %s", rec.Code, rec.Body.String())
	}
	ideaID := decodeCreatedID(t, rec.Body.Bytes())

	rec = performJSON(t, r, http.MethodGet, "/api/v1/gift-ideas", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list ideas: %d %s", rec.Code, rec.Body.String())
	}
	var list struct {
		Ideas []json.RawMessage `json:"ideas"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || len(list.Ideas) != 1 {
		t.Fatalf("ideas = %s (%v)", rec.Body.String(), err)
	}

	rec = performJSON(t, r, http.MethodPatch, "/api/v1/gift-ideas/"+itoa(ideaID), map[string]any{
		"title":         "Écouteurs",
		"recipientName": "Mamie",
		"notes":         "Sans fil",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("update idea: %d %s", rec.Code, rec.Body.String())
	}
	var updated struct {
		Title         string `json:"title"`
		RecipientName string `json:"recipientName"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if updated.Title != "Écouteurs" || updated.RecipientName != "Mamie" {
		t.Fatalf("updated = %+v", updated)
	}

	rec = performJSON(t, r, http.MethodDelete, "/api/v1/gift-ideas/"+itoa(ideaID), nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete idea: %d %s", rec.Code, rec.Body.String())
	}
}

func TestGiftIdeaVisibility(t *testing.T) {
	r, _ := newTestRouter(t)

	// The dev member is member 1. An idea for them must be invisible to them.
	rec := performJSON(t, r, http.MethodPost, "/api/v1/gift-ideas", map[string]any{
		"title":             "Cadeau surprise",
		"recipientMemberId": 1,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create hidden idea: %d %s", rec.Code, rec.Body.String())
	}
	ideaID := decodeCreatedID(t, rec.Body.Bytes())

	rec = performJSON(t, r, http.MethodGet, "/api/v1/gift-ideas", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list ideas: %d", rec.Code)
	}
	var list struct {
		Ideas []json.RawMessage `json:"ideas"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Ideas) != 0 {
		t.Fatalf("hidden idea leaked: %s", rec.Body.String())
	}

	rec = performJSON(t, r, http.MethodPatch, "/api/v1/gift-ideas/"+itoa(ideaID), map[string]any{
		"title": "Tentative",
	})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("patch hidden idea: %d %s", rec.Code, rec.Body.String())
	}
	rec = performJSON(t, r, http.MethodDelete, "/api/v1/gift-ideas/"+itoa(ideaID), nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("delete hidden idea: %d %s", rec.Code, rec.Body.String())
	}
}

func TestGiftIdeaValidation(t *testing.T) {
	r, _ := newTestRouter(t)

	cases := []map[string]any{
		{"title": ""},
		{"title": "Idée", "url": "pas-une-url"},
		{"title": "Idée", "recipientMemberId": 1, "recipientName": "Mamie"},
		{"title": "Idée", "recipientMemberId": 999},
	}
	for _, body := range cases {
		rec := performJSON(t, r, http.MethodPost, "/api/v1/gift-ideas", body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("body %v status = %d, want 400 (%s)", body, rec.Code, rec.Body.String())
		}
	}
}
