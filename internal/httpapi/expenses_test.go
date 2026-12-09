package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Wolfx56/xmascount/internal/domain"
)

type createdID struct {
	ID int64 `json:"id"`
}

func decodeCreatedID(t *testing.T, body []byte) int64 {
	t.Helper()
	var created createdID
	if err := json.Unmarshal(body, &created); err != nil {
		t.Fatalf("decode id: %v (%s)", err, body)
	}
	return created.ID
}

func createBob(t *testing.T, r http.Handler) int64 {
	t.Helper()
	rec := performJSON(t, r, http.MethodPost, "/api/v1/members", map[string]any{
		"name": "Bob", "email": "bob@example.com", "role": "member", "color": "#14532D",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create Bob: %d %s", rec.Code, rec.Body.String())
	}
	return decodeCreatedID(t, rec.Body.Bytes())
}

func TestGiftCRUD(t *testing.T) {
	r, _ := newTestRouter(t)
	bobID := createBob(t, r)

	rec := performJSON(t, r, http.MethodPost, "/api/v1/gifts", map[string]any{
		"title": "Coffret thé", "amountCents": 2499, "payerId": 1, "spentOn": "2026-12-09",
		"recipientMemberId": bobID,
		"split":             map[string]any{"mode": "equal", "memberIds": []int64{1}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create gift: %d %s", rec.Code, rec.Body.String())
	}
	var gift struct {
		ID          int64 `json:"id"`
		AmountCents int64 `json:"amountCents"`
		Shares      []struct {
			MemberID   int64 `json:"memberId"`
			ShareCents int64 `json:"shareCents"`
		} `json:"shares"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &gift); err != nil {
		t.Fatal(err)
	}
	if gift.ID == 0 || len(gift.Shares) != 1 {
		t.Fatalf("gift = %+v", gift)
	}
	var total int64
	for _, share := range gift.Shares {
		total += share.ShareCents
	}
	if total != gift.AmountCents {
		t.Fatalf("shares total = %d, amount = %d", total, gift.AmountCents)
	}

	rec = performJSON(t, r, http.MethodGet, "/api/v1/gifts", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list gifts: %d", rec.Code)
	}
	var list struct {
		Gifts []json.RawMessage `json:"gifts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || len(list.Gifts) != 1 {
		t.Fatalf("gifts = %s (%v)", rec.Body.String(), err)
	}

	rec = performJSON(t, r, http.MethodPatch, "/api/v1/gifts/"+itoa(gift.ID), map[string]any{
		"title": "Coffret premium", "amountCents": 3000, "payerId": bobID, "spentOn": "2026-12-10",
		"recipientName": "Mamie",
		"split": map[string]any{"mode": "custom", "shares": []map[string]any{
			{"memberId": 1, "shareCents": 1500},
			{"memberId": bobID, "shareCents": 1500},
		}},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("update gift: %d %s", rec.Code, rec.Body.String())
	}
	var updated struct {
		Title         string `json:"title"`
		RecipientName string `json:"recipientName"`
		RecipientID   *int64 `json:"recipientMemberId"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if updated.Title != "Coffret premium" || updated.RecipientName != "Mamie" || updated.RecipientID != nil {
		t.Fatalf("updated = %+v", updated)
	}

	rec = performJSON(t, r, http.MethodDelete, "/api/v1/gifts/"+itoa(gift.ID), nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete gift: %d %s", rec.Code, rec.Body.String())
	}
}

func TestGiftValidation(t *testing.T) {
	r, _ := newTestRouter(t)
	createBob(t, r)

	rec := performJSON(t, r, http.MethodPost, "/api/v1/gifts", map[string]any{
		"title": "Sans destinataire", "amountCents": 1000, "payerId": 1, "spentOn": "2026-12-09",
		"split": map[string]any{"mode": "equal", "memberIds": []int64{1}},
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing recipient status = %d %s", rec.Code, rec.Body.String())
	}

	rec = performJSON(t, r, http.MethodPost, "/api/v1/gifts", map[string]any{
		"title": "Mauvais split", "amountCents": 1000, "payerId": 1, "spentOn": "2026-12-09",
		"recipientMemberId": 2,
		"split": map[string]any{"mode": "custom", "shares": []map[string]any{
			{"memberId": 1, "shareCents": 500},
			{"memberId": 2, "shareCents": 400},
		}},
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid split status = %d %s", rec.Code, rec.Body.String())
	}
}

func TestGiftWithSharedPayersAndMultipleRecipients(t *testing.T) {
	r, _ := newTestRouter(t)
	bobID := createBob(t, r)
	charlieResponse := performJSON(t, r, http.MethodPost, "/api/v1/members", map[string]any{
		"name": "Charlie", "email": "charlie@example.com", "role": "member", "color": "#C9A227",
	})
	if charlieResponse.Code != http.StatusCreated {
		t.Fatalf("create Charlie: %d %s", charlieResponse.Code, charlieResponse.Body.String())
	}
	charlieID := decodeCreatedID(t, charlieResponse.Body.Bytes())
	danaResponse := performJSON(t, r, http.MethodPost, "/api/v1/members", map[string]any{
		"name": "Dana", "email": "dana@example.com", "role": "member", "color": "#7C3AED",
	})
	if danaResponse.Code != http.StatusCreated {
		t.Fatalf("create Dana: %d %s", danaResponse.Code, danaResponse.Body.String())
	}
	danaID := decodeCreatedID(t, danaResponse.Body.Bytes())

	rec := performJSON(t, r, http.MethodPost, "/api/v1/gifts", map[string]any{
		"title": "Cadeau commun", "amountCents": 1501, "payerId": 1,
		"payerIds": []int64{1, danaID}, "spentOn": "2026-12-09",
		"recipientMemberIds": []int64{bobID, charlieID},
		"split": map[string]any{"mode": "custom", "shares": []map[string]any{
			{"memberId": 1, "shareCents": 1501},
		}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create shared gift: %d %s", rec.Code, rec.Body.String())
	}
	var response struct {
		PayerIDs []int64 `json:"payerIds"`
		Payers   []struct {
			MemberID  int64 `json:"memberId"`
			PaidCents int64 `json:"paidCents"`
		} `json:"payerContributions"`
		Recipients []int64 `json:"recipientMemberIds"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.PayerIDs) != 2 || len(response.Payers) != 2 ||
		response.Payers[0].MemberID != 1 || response.Payers[0].PaidCents != 751 ||
		response.Payers[1].MemberID != danaID || response.Payers[1].PaidCents != 750 {
		t.Fatalf("shared payer response = %+v", response)
	}
	if len(response.Recipients) != 2 || response.Recipients[0] != bobID || response.Recipients[1] != charlieID {
		t.Fatalf("recipient response = %+v", response.Recipients)
	}

	rec = performJSON(t, r, http.MethodPost, "/api/v1/gifts", map[string]any{
		"title": "Destinataire dans les parts", "amountCents": 1000, "payerId": 1,
		"recipientMemberIds": []int64{bobID, charlieID}, "spentOn": "2026-12-09",
		"split": map[string]any{"mode": "equal", "memberIds": []int64{1, bobID}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("recipient as participant status = %d %s", rec.Code, rec.Body.String())
	}
}

func TestExpensesAndRecap(t *testing.T) {
	r, _ := newTestRouter(t)
	bobID := createBob(t, r)

	rec := performJSON(t, r, http.MethodPost, "/api/v1/gifts", map[string]any{
		"title": "Cadeau", "amountCents": 1000, "payerId": 1, "spentOn": "2026-12-09",
		"recipientName": "Mamie",
		"split":         map[string]any{"mode": "equal", "memberIds": []int64{1, bobID}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("gift: %d %s", rec.Code, rec.Body.String())
	}

	rec = performJSON(t, r, http.MethodPost, "/api/v1/expenses", map[string]any{
		"title": "Sapin", "amountCents": 3000, "payerId": bobID, "spentOn": "2026-12-10",
		"category": "deco",
		"split":    map[string]any{"mode": "equal", "memberIds": []int64{1, bobID}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("expense: %d %s", rec.Code, rec.Body.String())
	}

	rec = performJSON(t, r, http.MethodGet, "/api/v1/expenses?category=deco", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list expenses: %d", rec.Code)
	}
	var extraList struct {
		Expenses []json.RawMessage `json:"expenses"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &extraList); err != nil || len(extraList.Expenses) != 1 {
		t.Fatalf("expenses = %s (%v)", rec.Body.String(), err)
	}

	rec = performJSON(t, r, http.MethodGet, "/api/v1/recap", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("recap: %d %s", rec.Code, rec.Body.String())
	}
	var recap struct {
		Balances []struct {
			Member       struct{ Name string } `json:"member"`
			BalanceCents int64                 `json:"balanceCents"`
		} `json:"balances"`
		Settlements []struct {
			From int64 `json:"fromMemberId"`
			To   int64 `json:"toMemberId"`
			Amt  int64 `json:"amountCents"`
		} `json:"settlements"`
		Totals struct {
			ExpensesCents int64 `json:"expensesCents"`
			GiftsCents    int64 `json:"giftsCents"`
			ExtrasCents   int64 `json:"extrasCents"`
		} `json:"totals"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &recap); err != nil {
		t.Fatal(err)
	}
	if recap.Totals.ExpensesCents != 4000 || recap.Totals.GiftsCents != 1000 || recap.Totals.ExtrasCents != 3000 {
		t.Fatalf("totals = %+v", recap.Totals)
	}
	if len(recap.Balances) != 2 || len(recap.Settlements) != 1 {
		t.Fatalf("recap = %+v", recap)
	}
	// Alice paid 10, Bob paid 30 and each owes 20: Alice owes 10 to Bob.
	if recap.Settlements[0].From != 1 || recap.Settlements[0].To != bobID || recap.Settlements[0].Amt != 1000 {
		t.Fatalf("settlement = %+v", recap.Settlements[0])
	}

	// An archived member with a balance stays in the recap.
	rec = performJSON(t, r, http.MethodDelete, "/api/v1/members/"+itoa(bobID), nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("archive Bob: %d %s", rec.Code, rec.Body.String())
	}
	rec = performJSON(t, r, http.MethodGet, "/api/v1/recap", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("recap after archive: %d", rec.Code)
	}
	var after struct {
		Balances []json.RawMessage `json:"balances"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &after); err != nil || len(after.Balances) != 2 {
		t.Fatalf("balances after archive = %s", rec.Body.String())
	}
}

func TestExpenseCategoryValidation(t *testing.T) {
	r, _ := newTestRouter(t)
	rec := performJSON(t, r, http.MethodPost, "/api/v1/expenses", map[string]any{
		"title": "Autre", "amountCents": 1000, "payerId": 1, "spentOn": "2026-12-10",
		"category": "nope",
		"split":    map[string]any{"mode": "equal", "memberIds": []int64{1}},
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d %s", rec.Code, rec.Body.String())
	}
}

func TestGiftVisibility(t *testing.T) {
	r, _ := newTestRouter(t)
	bobID := createBob(t, r)

	// The authenticated member can buy a gift for themselves and remains able
	// to see it because they are financially involved.
	rec := performJSON(t, r, http.MethodPost, "/api/v1/gifts", map[string]any{
		"title": "Pour moi", "amountCents": 2000, "payerId": 1, "spentOn": "2026-12-09",
		"recipientMemberId": 1,
		"split":             map[string]any{"mode": "equal", "memberIds": []int64{1}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create self-purchased gift: %d %s", rec.Code, rec.Body.String())
	}
	rec = performJSON(t, r, http.MethodGet, "/api/v1/gifts", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Pour moi") {
		t.Fatalf("self-purchased gift should remain visible: %d %s", rec.Code, rec.Body.String())
	}

	// A user cannot create a surprise for themselves if they are not involved:
	// it would be hidden from them immediately after saving.
	rec = performJSON(t, r, http.MethodPost, "/api/v1/gifts", map[string]any{
		"title": "Surprise pour moi", "amountCents": 1000, "payerId": bobID, "spentOn": "2026-12-09",
		"recipientMemberId": 1,
		"split":             map[string]any{"mode": "equal", "memberIds": []int64{bobID}},
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("self-hidden gift status = %d %s", rec.Code, rec.Body.String())
	}

	rec = performJSON(t, r, http.MethodPost, "/api/v1/gifts", map[string]any{
		"title": "Surprise", "amountCents": 2000, "payerId": 1, "spentOn": "2026-12-09",
		"recipientMemberId":   bobID,
		"hiddenFromMemberIds": []int64{bobID},
		"split":               map[string]any{"mode": "equal", "memberIds": []int64{1}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create hidden gift: %d %s", rec.Code, rec.Body.String())
	}
	var created struct {
		Hidden []int64 `json:"hiddenFromMemberIds"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if len(created.Hidden) != 1 || created.Hidden[0] != bobID {
		t.Fatalf("hiddenFromMemberIds = %+v", created.Hidden)
	}

	// A payer cannot be hidden.
	rec = performJSON(t, r, http.MethodPost, "/api/v1/gifts", map[string]any{
		"title": "Mauvais", "amountCents": 1000, "payerId": 1, "spentOn": "2026-12-09",
		"recipientName": "Mamie", "hiddenFromMemberIds": []int64{1},
		"split": map[string]any{"mode": "equal", "memberIds": []int64{1}},
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("hide payer status = %d %s", rec.Code, rec.Body.String())
	}

	// A participant cannot be hidden.
	rec = performJSON(t, r, http.MethodPost, "/api/v1/gifts", map[string]any{
		"title": "Mauvais", "amountCents": 1000, "payerId": 1, "spentOn": "2026-12-09",
		"recipientName": "Mamie", "hiddenFromMemberIds": []int64{1, bobID},
		"split": map[string]any{"mode": "equal", "memberIds": []int64{1, bobID}},
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("hide participant status = %d %s", rec.Code, rec.Body.String())
	}

	// Extra expenses have no visibility.
	rec = performJSON(t, r, http.MethodPost, "/api/v1/expenses", map[string]any{
		"title": "Sapin", "amountCents": 1000, "payerId": 1, "spentOn": "2026-12-09",
		"category": "deco", "hiddenFromMemberIds": []int64{bobID},
		"split": map[string]any{"mode": "equal", "memberIds": []int64{1}},
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("extra visibility status = %d %s", rec.Code, rec.Body.String())
	}
}

func TestVisibleRecapExpenses(t *testing.T) {
	gift := domain.Expense{
		ID: 1, Kind: domain.KindGift, Title: "Surprise", AmountCents: 1000,
		HiddenFromIDs: []int64{3},
	}
	extra := domain.Expense{ID: 2, Kind: domain.KindExtra, Title: "Sapin", AmountCents: 500}
	visible, hasHidden := visibleRecapExpenses([]domain.Expense{gift, extra}, 3)
	if !hasHidden || len(visible) != 1 || visible[0].ID != extra.ID {
		t.Fatalf("visible = %+v, hasHidden = %v", visible, hasHidden)
	}
	visible, hasHidden = visibleRecapExpenses([]domain.Expense{gift, extra}, 1)
	if hasHidden || len(visible) != 2 {
		t.Fatalf("visible = %+v, hasHidden = %v", visible, hasHidden)
	}
}

func itoa(id int64) string {
	if id == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for id > 0 {
		i--
		buf[i] = byte('0' + id%10)
		id /= 10
	}
	return string(buf[i:])
}
