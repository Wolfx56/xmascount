package domain

import "testing"

func TestResolveMealItemShares(t *testing.T) {
	memberID := int64(1)
	shares, err := ResolveMealItemShares(1501, SplitInput{Mode: SplitEqual, MemberIDs: []int64{1, 2}}, &memberID)
	if err != nil {
		t.Fatalf("ResolveMealItemShares: %v", err)
	}
	if len(shares) != 2 || shares[0].MemberID != 1 || shares[0].ShareCents != 751 ||
		shares[1].MemberID != 2 || shares[1].ShareCents != 750 {
		t.Fatalf("shares = %+v", shares)
	}

	free, err := ResolveMealItemShares(0, SplitInput{}, nil)
	if err != nil || len(free) != 0 {
		t.Fatalf("free shares = %+v, %v", free, err)
	}

	if _, err := ResolveMealItemShares(1000, SplitInput{Mode: SplitEqual, MemberIDs: []int64{1}}, nil); err == nil {
		t.Fatal("expected an error when a priced dish has no assigned member")
	}
	if _, err := ResolveMealItemShares(-1, SplitInput{}, &memberID); err == nil {
		t.Fatal("expected an error for a negative price")
	}
	if _, err := ResolveMealItemShares(1000, SplitInput{Mode: SplitCustom, Shares: []Share{
		{MemberID: 1, ShareCents: 500},
	}}, &memberID); err == nil {
		t.Fatal("expected an error when custom shares do not sum to the price")
	}
}

func TestValidateMealItem(t *testing.T) {
	memberID := int64(1)
	if err := ValidateMealItem(MealItem{Title: "Eau"}); err != nil {
		t.Fatalf("free item: %v", err)
	}
	if err := ValidateMealItem(MealItem{
		Title: "Dinde", AmountCents: 1501,
		Shares: []Share{{MemberID: 1, ShareCents: 1501}},
	}); err == nil {
		t.Fatal("expected missing member error for a priced item")
	}
	if err := ValidateMealItem(MealItem{
		Title: "Dinde", MemberID: &memberID, AmountCents: 1501,
		Shares: []Share{{MemberID: 1, ShareCents: 1500}},
	}); err == nil {
		t.Fatal("expected sum mismatch error")
	}
	if err := ValidateMealItem(MealItem{
		Title: "Eau", Shares: []Share{{MemberID: 1, ShareCents: 0}},
	}); err == nil {
		t.Fatal("expected shares to be rejected on a free item")
	}
}

func TestMealItemExpensesFeedRecap(t *testing.T) {
	memberID := int64(1)
	shares, err := ResolveMealItemShares(1501, SplitInput{Mode: SplitEqual, MemberIDs: []int64{1, 2}}, &memberID)
	if err != nil {
		t.Fatal(err)
	}
	days := []MealDay{{
		ID: 1, Label: "Mardi 24 décembre",
		Meals: []Meal{{
			ID: 1, Label: "Dîner",
			Items: []MealItem{
				{ID: 1, Title: "Dinde", MemberID: &memberID, AmountCents: 1501, Shares: shares},
				{ID: 2, Title: "Eau", Shares: []Share{}},
			},
		}},
	}}
	expenses := MealItemExpenses(days)
	if len(expenses) != 1 || expenses[0].Kind != KindMeal || expenses[0].AmountCents != 1501 {
		t.Fatalf("meal expenses = %+v", expenses)
	}

	members := []Member{testMember(1, "Alice"), testMember(2, "Bob")}
	balances, transfers := ComputeRecap(members, expenses, nil)
	got := balanceMap(balances)
	if got[1] != 750 || got[2] != -750 {
		t.Fatalf("balances = %v, want Alice +750 and Bob -750", got)
	}
	var sum int64
	for _, balance := range balances {
		sum += balance.BalanceCents
	}
	if sum != 0 {
		t.Fatalf("balances sum = %d, want zero", sum)
	}
	if len(transfers) != 1 || transfers[0].FromMemberID != 2 ||
		transfers[0].ToMemberID != 1 || transfers[0].AmountCents != 750 {
		t.Fatalf("transfers = %+v", transfers)
	}
}
