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

func TestMealPurchaseRecapFlow(t *testing.T) {
	r, _ := newTestRouter(t)
	bobID := createBob(t, r)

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
		"title": "Dinde", "memberId": 1, "note": "Prévoir 5 kg", "amountCents": 1501,
		"split": map[string]any{"mode": "equal", "memberIds": []int64{1, bobID}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create priced item: %d %s", rec.Code, rec.Body.String())
	}
	var item struct {
		ID          int64 `json:"id"`
		Done        bool  `json:"done"`
		AmountCents int64 `json:"amountCents"`
		Shares      []struct {
			MemberID   int64 `json:"memberId"`
			ShareCents int64 `json:"shareCents"`
		} `json:"shares"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &item); err != nil {
		t.Fatal(err)
	}
	if item.AmountCents != 1501 || len(item.Shares) != 2 ||
		item.Shares[0].MemberID != 1 || item.Shares[0].ShareCents != 751 ||
		item.Shares[1].MemberID != bobID || item.Shares[1].ShareCents != 750 {
		t.Fatalf("created item = %+v", item)
	}

	// Toggling done sends the current price and shares and must preserve them.
	rec = performJSON(t, r, http.MethodPatch, "/api/v1/meal-items/"+itoa(item.ID), map[string]any{
		"title": "Dinde", "memberId": 1, "note": "Prévoir 6 kg", "done": true, "amountCents": 1501,
		"split": map[string]any{"mode": "custom", "shares": []map[string]any{
			{"memberId": 1, "shareCents": 751},
			{"memberId": bobID, "shareCents": 750},
		}},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("toggle priced item: %d %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &item); err != nil {
		t.Fatal(err)
	}
	if !item.Done || item.AmountCents != 1501 || len(item.Shares) != 2 {
		t.Fatalf("toggled item = %+v", item)
	}

	rec = performJSON(t, r, http.MethodGet, "/api/v1/recap", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("recap: %d %s", rec.Code, rec.Body.String())
	}
	var recap struct {
		Balances []struct {
			Member struct {
				ID int64 `json:"id"`
			} `json:"member"`
			PaidCents    int64 `json:"paidCents"`
			OwedCents    int64 `json:"owedCents"`
			BalanceCents int64 `json:"balanceCents"`
		} `json:"balances"`
		Meals []struct {
			ID          int64  `json:"id"`
			DayLabel    string `json:"dayLabel"`
			MealLabel   string `json:"mealLabel"`
			Title       string `json:"title"`
			MemberID    int64  `json:"memberId"`
			AmountCents int64  `json:"amountCents"`
			Shares      []struct {
				MemberID   int64 `json:"memberId"`
				ShareCents int64 `json:"shareCents"`
			} `json:"shares"`
		} `json:"meals"`
		Totals struct {
			ExpensesCents int64 `json:"expensesCents"`
			MealsCents    int64 `json:"mealsCents"`
			MealCount     int   `json:"mealCount"`
		} `json:"totals"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &recap); err != nil {
		t.Fatal(err)
	}
	balances := make(map[int64]int64, len(recap.Balances))
	paid := make(map[int64]int64, len(recap.Balances))
	for _, balance := range recap.Balances {
		balances[balance.Member.ID] = balance.BalanceCents
		paid[balance.Member.ID] = balance.PaidCents
	}
	if paid[1] != 1501 || balances[1] != 750 || balances[bobID] != -750 {
		t.Fatalf("balances = %+v (paid=%v)", recap.Balances, paid)
	}
	if len(recap.Meals) != 1 || recap.Meals[0].ID != item.ID ||
		recap.Meals[0].DayLabel != "Mardi 24 décembre" || recap.Meals[0].MealLabel != "Dîner" ||
		recap.Meals[0].Title != "Dinde" || recap.Meals[0].MemberID != 1 ||
		recap.Meals[0].AmountCents != 1501 || len(recap.Meals[0].Shares) != 2 {
		t.Fatalf("recap meals = %+v", recap.Meals)
	}
	if recap.Totals.ExpensesCents != 1501 || recap.Totals.MealsCents != 1501 || recap.Totals.MealCount != 1 {
		t.Fatalf("totals = %+v", recap.Totals)
	}

	// Meal purchases count in the balances used to validate reimbursements.
	rec = performJSON(t, r, http.MethodPost, "/api/v1/reimbursements", map[string]any{
		"fromMemberId": bobID, "toMemberId": 1, "amountCents": 500,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("reimbursement after meal purchase: %d %s", rec.Code, rec.Body.String())
	}

	rec = performJSON(t, r, http.MethodPatch, "/api/v1/meal-items/"+itoa(item.ID), map[string]any{
		"title": "Dinde", "memberId": 1, "note": "Prévoir 6 kg", "done": true, "amountCents": 0,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("clear price: %d %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &item); err != nil {
		t.Fatal(err)
	}
	if item.AmountCents != 0 || len(item.Shares) != 0 {
		t.Fatalf("cleared item = %+v", item)
	}

	rec = performJSON(t, r, http.MethodGet, "/api/v1/recap", nil)
	if err := json.Unmarshal(rec.Body.Bytes(), &recap); err != nil {
		t.Fatal(err)
	}
	if len(recap.Meals) != 0 || recap.Totals.MealsCents != 0 || recap.Totals.MealCount != 0 ||
		recap.Totals.ExpensesCents != 0 {
		t.Fatalf("recap after clearing price = %+v totals=%+v", recap.Meals, recap.Totals)
	}
}

func TestMealPurchaseValidation(t *testing.T) {
	r, _ := newTestRouter(t)
	bobID := createBob(t, r)
	rec := performJSON(t, r, http.MethodPost, "/api/v1/meal-days", map[string]any{"label": "Jour"})
	dayID := decodeCreatedID(t, rec.Body.Bytes())
	rec = performJSON(t, r, http.MethodPost, "/api/v1/meal-days/"+itoa(dayID)+"/meals", map[string]any{"label": "Dîner"})
	mealID := decodeCreatedID(t, rec.Body.Bytes())
	itemsPath := "/api/v1/meals/" + itoa(mealID) + "/items"

	cases := []struct {
		name string
		body map[string]any
	}{
		{
			name: "price without assigned member",
			body: map[string]any{"title": "Dinde", "amountCents": 1000,
				"split": map[string]any{"mode": "equal", "memberIds": []int64{1}}},
		},
		{
			name: "negative price",
			body: map[string]any{"title": "Dinde", "memberId": 1, "amountCents": -1},
		},
		{
			name: "custom split mismatch",
			body: map[string]any{"title": "Dinde", "memberId": 1, "amountCents": 1000,
				"split": map[string]any{"mode": "custom", "shares": []map[string]any{
					{"memberId": 1, "shareCents": 900},
				}}},
		},
		{
			name: "unknown participant",
			body: map[string]any{"title": "Dinde", "memberId": 1, "amountCents": 1000,
				"split": map[string]any{"mode": "equal", "memberIds": []int64{9999}}},
		},
		{
			name: "unknown assigned member",
			body: map[string]any{"title": "Dinde", "memberId": 9999, "amountCents": 1000,
				"split": map[string]any{"mode": "equal", "memberIds": []int64{1}}},
		},
	}
	for _, tc := range cases {
		rec := performJSON(t, r, http.MethodPost, itemsPath, tc.body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s: status = %d %s, want 400", tc.name, rec.Code, rec.Body.String())
		}
	}

	rec = performJSON(t, r, http.MethodPost, itemsPath, map[string]any{"title": "Eau"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("free dish without member: %d %s", rec.Code, rec.Body.String())
	}

	rec = performJSON(t, r, http.MethodPost, itemsPath, map[string]any{
		"title": "Bûche", "memberId": 1, "amountCents": 1200,
		"split": map[string]any{"mode": "equal", "memberIds": []int64{1, bobID}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("valid priced dish: %d %s", rec.Code, rec.Body.String())
	}
	itemID := decodeCreatedID(t, rec.Body.Bytes())
	rec = performJSON(t, r, http.MethodPatch, "/api/v1/meal-items/"+itoa(itemID), map[string]any{
		"title": "Bûche", "memberId": 1, "amountCents": 1200, "done": true,
		"split": map[string]any{"mode": "custom", "shares": []map[string]any{
			{"memberId": 1, "shareCents": 1000},
		}},
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid updated split status = %d %s, want 400", rec.Code, rec.Body.String())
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
