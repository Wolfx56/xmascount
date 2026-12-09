package domain

import (
	"strings"
	"testing"
)

func TestComputeEqualSharesPayerFirst(t *testing.T) {
	shares, err := ComputeEqualShares(2499, []int64{2, 1}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(shares) != 2 {
		t.Fatalf("shares = %+v", shares)
	}
	if shares[0].MemberID != 1 || shares[0].ShareCents != 1250 {
		t.Fatalf("payer share = %+v, want 1250", shares[0])
	}
	if shares[1].MemberID != 2 || shares[1].ShareCents != 1249 {
		t.Fatalf("other share = %+v, want 1249", shares[1])
	}
}

func TestComputeEqualPayerContributions(t *testing.T) {
	contributions, err := ComputeEqualPayerContributions(1501, []int64{2, 1})
	if err != nil {
		t.Fatal(err)
	}
	want := []PayerContribution{
		{MemberID: 1, PaidCents: 751},
		{MemberID: 2, PaidCents: 750},
	}
	if len(contributions) != len(want) {
		t.Fatalf("contributions = %+v, want %+v", contributions, want)
	}
	for i := range want {
		if contributions[i] != want[i] {
			t.Fatalf("contributions = %+v, want %+v", contributions, want)
		}
	}
}

func TestComputeEqualPayerContributionsRejectsInvalidPayers(t *testing.T) {
	for _, ids := range [][]int64{nil, {1, 1}, {1, 2, 3}, {0}} {
		if _, err := ComputeEqualPayerContributions(1000, ids); err == nil {
			t.Fatalf("expected invalid payer list %v to be rejected", ids)
		}
	}
}

func TestComputeEqualSharesPayerOutside(t *testing.T) {
	shares, err := ComputeEqualShares(10000, []int64{4, 2, 3}, 1)
	if err != nil {
		t.Fatal(err)
	}
	want := []Share{
		{MemberID: 2, ShareCents: 3334},
		{MemberID: 3, ShareCents: 3333},
		{MemberID: 4, ShareCents: 3333},
	}
	for i := range want {
		if shares[i] != want[i] {
			t.Fatalf("shares = %+v, want %+v", shares, want)
		}
	}
}

func TestComputeEqualSharesDeduplicates(t *testing.T) {
	shares, err := ComputeEqualShares(100, []int64{1, 1, 2}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(shares) != 2 {
		t.Fatalf("shares = %+v", shares)
	}
}

func TestComputeEqualSharesRejectsTooSmallAmount(t *testing.T) {
	if _, err := ComputeEqualShares(2, []int64{1, 2, 3}, 1); err == nil {
		t.Fatal("expected an error")
	}
}

func TestValidateCustomShares(t *testing.T) {
	shares, err := ValidateCustomShares(1000, []Share{{MemberID: 2, ShareCents: 400}, {MemberID: 1, ShareCents: 600}})
	if err != nil {
		t.Fatal(err)
	}
	if shares[0].MemberID != 1 || shares[0].ShareCents != 600 {
		t.Fatalf("shares not sorted: %+v", shares)
	}

	cases := []struct {
		name   string
		shares []Share
	}{
		{"sum mismatch", []Share{{MemberID: 1, ShareCents: 900}}},
		{"negative", []Share{{MemberID: 1, ShareCents: -1}, {MemberID: 2, ShareCents: 1001}}},
		{"duplicate member", []Share{{MemberID: 1, ShareCents: 500}, {MemberID: 1, ShareCents: 500}}},
		{"zero only", []Share{{MemberID: 1, ShareCents: 0}}},
		{"no participants", nil},
	}
	for _, tc := range cases {
		if _, err := ValidateCustomShares(1000, tc.shares); err == nil {
			t.Fatalf("%s: expected an error", tc.name)
		}
	}
}

func TestResolveSplit(t *testing.T) {
	if _, err := ResolveSplit(1000, SplitInput{Mode: SplitEqual, MemberIDs: []int64{1, 2}}, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveSplit(1000, SplitInput{Mode: SplitCustom, Shares: []Share{{MemberID: 1, ShareCents: 1000}}}, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveSplit(1000, SplitInput{Mode: "nope"}, 1); err == nil {
		t.Fatal("expected an error")
	}
}

func validGift() Expense {
	recipient := int64(2)
	return Expense{
		Kind: KindGift, Title: "Coffret thé", AmountCents: 2499, PayerID: 1,
		SpentOn: "2026-12-09", RecipientMemberID: &recipient,
		Shares: []Share{{MemberID: 1, ShareCents: 2499}},
	}
}

func TestValidateExpenseGift(t *testing.T) {
	if err := ValidateExpense(validGift()); err != nil {
		t.Fatalf("valid gift rejected: %v", err)
	}

	both := validGift()
	both.RecipientName = "Mamie"
	if err := ValidateExpense(both); err == nil {
		t.Fatal("member and free-text recipient should be rejected")
	}

	noRecipient := validGift()
	noRecipient.RecipientMemberID = nil
	if err := ValidateExpense(noRecipient); err == nil {
		t.Fatal("missing recipient should be rejected")
	}

	multipleRecipients := validGift()
	multipleRecipients.RecipientMemberIDs = []int64{2, 3}
	multipleRecipients.Shares = []Share{{MemberID: 1, ShareCents: 2499}}
	if err := ValidateExpense(multipleRecipients); err != nil {
		t.Fatalf("multiple recipients rejected: %v", err)
	}
	multipleRecipients.Shares = []Share{{MemberID: 2, ShareCents: 2499}}
	if err := ValidateExpense(multipleRecipients); err != nil {
		t.Fatalf("recipient participating in the gift rejected: %v", err)
	}

	selfGift := validGift()
	selfGift.PayerID = 2
	selfGift.RecipientMemberID = &selfGift.PayerID
	selfGift.RecipientMemberIDs = []int64{2}
	selfGift.Shares = []Share{{MemberID: 2, ShareCents: selfGift.AmountCents}}
	if err := ValidateExpense(selfGift); err != nil {
		t.Fatalf("gift bought for oneself rejected: %v", err)
	}

	badURL := validGift()
	badURL.URL = "javascript:alert(1)"
	if err := ValidateExpense(badURL); err == nil {
		t.Fatal("invalid URL should be rejected")
	}
}

func TestValidateExpenseExtra(t *testing.T) {
	expense := Expense{
		Kind: KindExtra, Title: "Sapin", AmountCents: 3500, PayerID: 2,
		SpentOn: "2026-12-10", Category: CategoryDeco,
		Shares: []Share{{MemberID: 1, ShareCents: 1750}, {MemberID: 2, ShareCents: 1750}},
	}
	if err := ValidateExpense(expense); err != nil {
		t.Fatalf("valid extra rejected: %v", err)
	}
	expense.Category = "gift-wrap"
	if err := ValidateExpense(expense); err == nil {
		t.Fatal("invalid category should be rejected")
	}
	expense.Category = CategoryOther
	expense.Shares[0].ShareCents = 1
	if err := ValidateExpense(expense); err == nil || !strings.Contains(err.Error(), "somme") {
		t.Fatalf("sum mismatch error = %v", err)
	}
}

func TestExpenseHiddenFrom(t *testing.T) {
	expense := validGift()
	expense.HiddenFromIDs = []int64{3, 5}
	if !expense.HiddenFrom(3) || !expense.HiddenFrom(5) {
		t.Fatal("expected gift to be hidden")
	}
	if !expense.HiddenFrom(2) {
		t.Fatal("gift should be hidden from its recipient")
	}
	expense.PayerIDs = []int64{2}
	if expense.HiddenFrom(2) {
		t.Fatal("recipient who paid for the gift should see it")
	}
	expense.PayerIDs = nil
	expense.Shares = []Share{{MemberID: 2, ShareCents: expense.AmountCents}}
	if expense.HiddenFrom(2) {
		t.Fatal("recipient participating in the gift should see it")
	}
}
