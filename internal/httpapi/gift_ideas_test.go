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
		"title":              "Cadeau surprise",
		"recipientMemberIds": []int{1},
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

func TestGiftIdeaMultipleRecipients(t *testing.T) {
	r, _ := newTestRouter(t)

	rec := performJSON(t, r, http.MethodPost, "/api/v1/members", map[string]any{
		"name": "Bob", "email": "bob@example.com", "role": "member", "color": "#14532D",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create member: %d %s", rec.Code, rec.Body.String())
	}
	var bob struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &bob); err != nil || bob.ID == 0 {
		t.Fatalf("member = %s (%v)", rec.Body.String(), err)
	}

	rec = performJSON(t, r, http.MethodPost, "/api/v1/gift-ideas", map[string]any{
		"title":              "Rallonge de chantier",
		"recipientMemberIds": []int64{bob.ID, bob.ID},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create idea: %d %s", rec.Code, rec.Body.String())
	}
	var created struct {
		ID                 int64   `json:"id"`
		RecipientMemberID  *int64  `json:"recipientMemberId"`
		RecipientMemberIDs []int64 `json:"recipientMemberIds"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if len(created.RecipientMemberIDs) != 1 || created.RecipientMemberIDs[0] != bob.ID {
		t.Fatalf("recipients = %+v, want a single deduplicated member", created.RecipientMemberIDs)
	}
	if created.RecipientMemberID == nil || *created.RecipientMemberID != bob.ID {
		t.Fatalf("legacy recipient = %v, want %d", created.RecipientMemberID, bob.ID)
	}

	// The legacy single field remains accepted and maps to the same list.
	rec = performJSON(t, r, http.MethodPatch, "/api/v1/gift-ideas/"+itoa(created.ID), map[string]any{
		"title":             "Rallonge",
		"recipientMemberId": bob.ID,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("legacy patch: %d %s", rec.Code, rec.Body.String())
	}
	var updated struct {
		RecipientMemberIDs []int64 `json:"recipientMemberIds"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if len(updated.RecipientMemberIDs) != 1 || updated.RecipientMemberIDs[0] != bob.ID {
		t.Fatalf("legacy recipients = %+v", updated.RecipientMemberIDs)
	}
}

func TestGiftIdeaValidation(t *testing.T) {
	r, _ := newTestRouter(t)

	cases := []map[string]any{
		{"title": ""},
		{"title": "Idée", "url": "pas-une-url"},
		{"title": "Idée", "recipientMemberId": 1, "recipientName": "Mamie"},
		{"title": "Idée", "recipientMemberIds": []int{1}, "recipientName": "Mamie"},
		{"title": "Idée", "recipientMemberId": 999},
		{"title": "Idée", "recipientMemberIds": []int{1, 999}},
		{"title": "Idée", "recipientMemberIds": []int{0}},
	}
	for _, body := range cases {
		rec := performJSON(t, r, http.MethodPost, "/api/v1/gift-ideas", body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("body %v status = %d, want 400 (%s)", body, rec.Code, rec.Body.String())
		}
	}
}
