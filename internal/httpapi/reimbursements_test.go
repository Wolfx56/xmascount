package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func createDebtForBob(t *testing.T, r http.Handler, bobID int64) {
	t.Helper()
	rec := performJSON(t, r, http.MethodPost, "/api/v1/expenses", map[string]any{
		"title": "Sapin", "amountCents": 1000, "payerId": 1, "spentOn": "2026-12-10",
		"category": "deco",
		"split":    map[string]any{"mode": "equal", "memberIds": []int64{1, bobID}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create expense: %d %s", rec.Code, rec.Body.String())
	}
}

func TestReimbursementsFlow(t *testing.T) {
	r, _ := newTestRouter(t)
	bobID := createBob(t, r)
	createDebtForBob(t, r, bobID)

	rec := performJSON(t, r, http.MethodGet, "/api/v1/recap", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("recap: %d %s", rec.Code, rec.Body.String())
	}
	var before struct {
		Settlements []struct {
			From int64 `json:"fromMemberId"`
			To   int64 `json:"toMemberId"`
			Amt  int64 `json:"amountCents"`
		} `json:"settlements"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &before); err != nil {
		t.Fatal(err)
	}
	if len(before.Settlements) != 1 || before.Settlements[0].From != bobID || before.Settlements[0].Amt != 500 {
		t.Fatalf("settlements = %+v", before.Settlements)
	}

	rec = performJSON(t, r, http.MethodPost, "/api/v1/reimbursements", map[string]any{
		"fromMemberId": bobID, "toMemberId": 1, "amountCents": 500,
		"paidOn": "2026-12-14", "note": "Virement Lydia",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create reimbursement: %d %s", rec.Code, rec.Body.String())
	}
	reimbursementID := decodeCreatedID(t, rec.Body.Bytes())

	rec = performJSON(t, r, http.MethodGet, "/api/v1/recap", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("recap after reimbursement: %d", rec.Code)
	}
	var after struct {
		Balances []struct {
			MemberID     int64 `json:"memberId"`
			BalanceCents int64 `json:"balanceCents"`
			PaidCents    int64 `json:"paidCents"`
		} `json:"balances"`
		Settlements    []json.RawMessage `json:"settlements"`
		Reimbursements []struct {
			ID          int64  `json:"id"`
			From        int64  `json:"fromMemberId"`
			To          int64  `json:"toMemberId"`
			AmountCents int64  `json:"amountCents"`
			PaidOn      string `json:"paidOn"`
			Note        string `json:"note"`
			CreatedAt   string `json:"createdAt"`
		} `json:"reimbursements"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &after); err != nil {
		t.Fatal(err)
	}
	for _, balance := range after.Balances {
		if balance.BalanceCents != 0 {
			t.Fatalf("balance after reimbursement = %+v, want zero", balance)
		}
	}
	if len(after.Settlements) != 0 {
		t.Fatalf("settlements = %s, want none", rec.Body.String())
	}
	if len(after.Reimbursements) != 1 || after.Reimbursements[0].ID != reimbursementID ||
		after.Reimbursements[0].From != bobID || after.Reimbursements[0].To != 1 ||
		after.Reimbursements[0].AmountCents != 500 || after.Reimbursements[0].CreatedAt == "" ||
		after.Reimbursements[0].PaidOn != "2026-12-14" || after.Reimbursements[0].Note != "Virement Lydia" {
		t.Fatalf("reimbursements = %+v", after.Reimbursements)
	}

	// The debt is settled: sending the same reimbursement again is stale.
	rec = performJSON(t, r, http.MethodPost, "/api/v1/reimbursements", map[string]any{
		"fromMemberId": bobID, "toMemberId": 1, "amountCents": 500,
	})
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate reimbursement status = %d %s", rec.Code, rec.Body.String())
	}

	rec = performJSON(t, r, http.MethodDelete, "/api/v1/reimbursements/"+itoa(reimbursementID), nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete reimbursement status = %d %s", rec.Code, rec.Body.String())
	}
	rec = performJSON(t, r, http.MethodDelete, "/api/v1/reimbursements/"+itoa(reimbursementID), nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("second delete status = %d %s", rec.Code, rec.Body.String())
	}

	rec = performJSON(t, r, http.MethodGet, "/api/v1/recap", nil)
	if err := json.Unmarshal(rec.Body.Bytes(), &after); err != nil {
		t.Fatal(err)
	}
	if len(after.Settlements) != 1 || len(after.Reimbursements) != 0 {
		t.Fatalf("recap after delete = %s", rec.Body.String())
	}
}

func TestReimbursementValidation(t *testing.T) {
	r, _ := newTestRouter(t)
	bobID := createBob(t, r)
	createDebtForBob(t, r, bobID)

	cases := []struct {
		name   string
		body   map[string]any
		status int
	}{
		{
			name:   "zero amount",
			body:   map[string]any{"fromMemberId": bobID, "toMemberId": 1, "amountCents": 0},
			status: http.StatusBadRequest,
		},
		{
			name:   "same member",
			body:   map[string]any{"fromMemberId": bobID, "toMemberId": bobID, "amountCents": 100},
			status: http.StatusBadRequest,
		},
		{
			name:   "unknown member",
			body:   map[string]any{"fromMemberId": bobID, "toMemberId": 9999, "amountCents": 100},
			status: http.StatusBadRequest,
		},
		{
			name:   "overpay",
			body:   map[string]any{"fromMemberId": bobID, "toMemberId": 1, "amountCents": 501},
			status: http.StatusConflict,
		},
		{
			name:   "wrong direction",
			body:   map[string]any{"fromMemberId": 1, "toMemberId": bobID, "amountCents": 100},
			status: http.StatusConflict,
		},
		{
			name: "invalid date",
			body: map[string]any{
				"fromMemberId": bobID, "toMemberId": 1, "amountCents": 100,
				"paidOn": "14/12/2026",
			},
			status: http.StatusBadRequest,
		},
		{
			name: "note too long",
			body: map[string]any{
				"fromMemberId": bobID, "toMemberId": 1, "amountCents": 100,
				"note": strings.Repeat("a", 501),
			},
			status: http.StatusBadRequest,
		},
	}
	for _, tc := range cases {
		rec := performJSON(t, r, http.MethodPost, "/api/v1/reimbursements", tc.body)
		if rec.Code != tc.status {
			t.Fatalf("%s: status = %d %s, want %d", tc.name, rec.Code, rec.Body.String(), tc.status)
		}
	}
}

func TestReimbursementPartialPayments(t *testing.T) {
	r, _ := newTestRouter(t)
	bobID := createBob(t, r)
	createDebtForBob(t, r, bobID)

	rec := performJSON(t, r, http.MethodPost, "/api/v1/reimbursements", map[string]any{
		"fromMemberId": bobID, "toMemberId": 1, "amountCents": 200,
		"paidOn": "2026-12-14", "note": "Premier virement",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("partial reimbursement: %d %s", rec.Code, rec.Body.String())
	}

	rec = performJSON(t, r, http.MethodGet, "/api/v1/recap", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("recap: %d %s", rec.Code, rec.Body.String())
	}
	var after struct {
		Settlements []struct {
			From int64 `json:"fromMemberId"`
			To   int64 `json:"toMemberId"`
			Amt  int64 `json:"amountCents"`
		} `json:"settlements"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &after); err != nil {
		t.Fatal(err)
	}
	if len(after.Settlements) != 1 || after.Settlements[0].From != bobID ||
		after.Settlements[0].To != 1 || after.Settlements[0].Amt != 300 {
		t.Fatalf("settlements after partial payment = %+v", after.Settlements)
	}

	// The remaining 300 cents can be recorded as a second payment.
	rec = performJSON(t, r, http.MethodPost, "/api/v1/reimbursements", map[string]any{
		"fromMemberId": bobID, "toMemberId": 1, "amountCents": 300,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("second partial reimbursement: %d %s", rec.Code, rec.Body.String())
	}

	rec = performJSON(t, r, http.MethodGet, "/api/v1/recap", nil)
	if err := json.Unmarshal(rec.Body.Bytes(), &after); err != nil {
		t.Fatal(err)
	}
	if len(after.Settlements) != 0 {
		t.Fatalf("settlements after full payment = %+v", after.Settlements)
	}
}
