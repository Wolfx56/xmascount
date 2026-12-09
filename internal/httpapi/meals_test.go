package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestMealsFlow(t *testing.T) {
	r, _ := newTestRouter(t)

	rec := performJSON(t, r, http.MethodPost, "/api/v1/meal-days", map[string]any{
		"label": "Mardi 24 décembre", "date": "2026-12-24",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create day: %d %s", rec.Code, rec.Body.String())
	}
	dayID := decodeCreatedID(t, rec.Body.Bytes())

	rec = performJSON(t, r, http.MethodPost, "/api/v1/meal-days/"+itoa(dayID)+"/meals", map[string]any{
		"label": "Dîner", "time": "20:00",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create meal: %d %s", rec.Code, rec.Body.String())
	}
	mealID := decodeCreatedID(t, rec.Body.Bytes())

	rec = performJSON(t, r, http.MethodPost, "/api/v1/meals/"+itoa(mealID)+"/items", map[string]any{
		"title": "Dinde", "memberId": 1, "note": "Prévoir 5 kg",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create item: %d %s", rec.Code, rec.Body.String())
	}
	itemID := decodeCreatedID(t, rec.Body.Bytes())

	rec = performJSON(t, r, http.MethodGet, "/api/v1/meal-days", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list days: %d", rec.Code)
	}
	var tree struct {
		Days []struct {
			ID    int64  `json:"id"`
			Label string `json:"label"`
			Meals []struct {
				Label string `json:"label"`
				Items []struct {
					ID    int64 `json:"id"`
					Title string
					Done  bool
				} `json:"items"`
			} `json:"meals"`
		} `json:"days"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &tree); err != nil {
		t.Fatal(err)
	}
	if len(tree.Days) != 1 || len(tree.Days[0].Meals) != 1 || len(tree.Days[0].Meals[0].Items) != 1 {
		t.Fatalf("tree = %s", rec.Body.String())
	}
	if tree.Days[0].Meals[0].Items[0].Title != "Dinde" {
		t.Fatalf("item = %+v", tree.Days[0].Meals[0].Items[0])
	}

	rec = performJSON(t, r, http.MethodPatch, "/api/v1/meal-items/"+itoa(itemID), map[string]any{
		"title": "Dinde", "memberId": 1, "note": "Prévoir 6 kg", "done": true,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("update item: %d %s", rec.Code, rec.Body.String())
	}
	var item struct {
		Done bool   `json:"done"`
		Note string `json:"note"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &item); err != nil || !item.Done || item.Note != "Prévoir 6 kg" {
		t.Fatalf("item = %+v, %v", item, err)
	}

	rec = performJSON(t, r, http.MethodPost, "/api/v1/meal-days", map[string]any{
		"label": "Mercredi 25 décembre", "date": "2026-12-25",
	})
	secondDayID := decodeCreatedID(t, rec.Body.Bytes())
	rec = performJSON(t, r, http.MethodPatch, "/api/v1/meal-days/"+itoa(secondDayID)+"/move", map[string]any{"direction": "up"})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("move day: %d %s", rec.Code, rec.Body.String())
	}
	rec = performJSON(t, r, http.MethodGet, "/api/v1/meal-days", nil)
	if err := json.Unmarshal(rec.Body.Bytes(), &tree); err != nil {
		t.Fatal(err)
	}
	if tree.Days[0].ID != secondDayID {
		t.Fatalf("days order = %+v", tree.Days)
	}

	rec = performJSON(t, r, http.MethodDelete, "/api/v1/meal-days/"+itoa(dayID), nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete day: %d %s", rec.Code, rec.Body.String())
	}
	rec = performJSON(t, r, http.MethodDelete, "/api/v1/meals/"+itoa(mealID), nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("deleted meal status = %d, want 404", rec.Code)
	}
}

func TestMealValidation(t *testing.T) {
	r, _ := newTestRouter(t)

	rec := performJSON(t, r, http.MethodPost, "/api/v1/meal-days", map[string]any{"label": "  "})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty label status = %d", rec.Code)
	}
	rec = performJSON(t, r, http.MethodPost, "/api/v1/meal-days", map[string]any{"label": "Jour", "date": "24/12/2026"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid date status = %d", rec.Code)
	}

	rec = performJSON(t, r, http.MethodPost, "/api/v1/meal-days", map[string]any{"label": "Jour"})
	dayID := decodeCreatedID(t, rec.Body.Bytes())
	rec = performJSON(t, r, http.MethodPost, "/api/v1/meal-days/"+itoa(dayID)+"/meals", map[string]any{
		"label": "Dîner", "time": "25:00",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid time status = %d", rec.Code)
	}

	rec = performJSON(t, r, http.MethodPost, "/api/v1/meal-days/"+itoa(dayID)+"/meals", map[string]any{"label": "Dîner"})
	mealID := decodeCreatedID(t, rec.Body.Bytes())
	rec = performJSON(t, r, http.MethodPost, "/api/v1/meals/"+itoa(mealID)+"/items", map[string]any{
		"title": "Plat", "memberId": 999,
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown member status = %d", rec.Code)
	}

	rec = performJSON(t, r, http.MethodPatch, "/api/v1/meal-days/"+itoa(dayID)+"/move", map[string]any{"direction": "sideways"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid direction status = %d", rec.Code)
	}
}
