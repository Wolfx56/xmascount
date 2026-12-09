package domain

import "testing"

func testMember(id int64, name string) Member {
	return Member{ID: id, Name: name}
}

func testExpense(amount, payer int64, shares map[int64]int64) Expense {
	e := Expense{AmountCents: amount, PayerID: payer}
	for memberID, cents := range shares {
		e.Shares = append(e.Shares, Share{MemberID: memberID, ShareCents: cents})
	}
	return e
}

func balanceMap(balances []Balance) map[int64]int64 {
	out := make(map[int64]int64, len(balances))
	for _, b := range balances {
		out[b.MemberID] = b.BalanceCents
	}
	return out
}

func TestComputeRecapSimple(t *testing.T) {
	members := []Member{testMember(1, "Alice"), testMember(2, "Bob")}
	expenses := []Expense{
		testExpense(1000, 1, map[int64]int64{1: 500, 2: 500}),
	}

	balances, transfers := ComputeRecap(members, expenses)
	got := balanceMap(balances)
	if got[1] != 500 || got[2] != -500 {
		t.Fatalf("balances = %v, want Alice +500 and Bob -500", got)
	}
	if len(transfers) != 1 {
		t.Fatalf("transfers = %v, want exactly one", transfers)
	}
	want := Transfer{FromMemberID: 2, ToMemberID: 1, AmountCents: 500}
	if transfers[0] != want {
		t.Fatalf("transfer = %+v, want %+v", transfers[0], want)
	}
}

func TestComputeRecapPayerNotParticipant(t *testing.T) {
	members := []Member{testMember(1, "Alice"), testMember(2, "Bob")}
	expenses := []Expense{
		testExpense(2000, 1, map[int64]int64{2: 2000}),
	}

	balances, transfers := ComputeRecap(members, expenses)
	got := balanceMap(balances)
	if got[1] != 2000 || got[2] != -2000 {
		t.Fatalf("balances = %v, want Alice +2000 and Bob -2000", got)
	}
	if len(transfers) != 1 || transfers[0].FromMemberID != 2 || transfers[0].ToMemberID != 1 || transfers[0].AmountCents != 2000 {
		t.Fatalf("transfers = %+v", transfers)
	}
}

func TestComputeRecapSharedPayers(t *testing.T) {
	members := []Member{testMember(1, "Alice"), testMember(2, "Bob"), testMember(3, "Chloé")}
	expense := testExpense(1501, 1, map[int64]int64{3: 1501})
	expense.PayerIDs = []int64{1, 2}

	balances, transfers := ComputeRecap(members, []Expense{expense})
	got := balanceMap(balances)
	if got[1] != 751 || got[2] != 750 || got[3] != -1501 {
		t.Fatalf("balances = %v, want Alice +751, Bob +750, Chloé -1501", got)
	}
	var sum int64
	for _, balance := range balances {
		sum += balance.BalanceCents
	}
	if sum != 0 {
		t.Fatalf("balances sum = %d, want zero", sum)
	}
	if len(transfers) != 2 || transfers[0].AmountCents+transfers[1].AmountCents != 1501 {
		t.Fatalf("transfers = %+v, want two transfers totaling 1501 cents", transfers)
	}
}

func TestComputeRecapMultipleExpensesAndZeroSum(t *testing.T) {
	members := []Member{
		testMember(1, "Alice"),
		testMember(2, "Bob"),
		testMember(3, "Chloé"),
	}
	expenses := []Expense{
		testExpense(10000, 1, map[int64]int64{1: 3334, 2: 3333, 3: 3333}),
		testExpense(3000, 2, map[int64]int64{1: 1000, 2: 1000, 3: 1000}),
		testExpense(500, 3, map[int64]int64{1: 500}),
	}

	balances, transfers := ComputeRecap(members, expenses)
	var sum int64
	for _, b := range balances {
		sum += b.BalanceCents
	}
	if sum != 0 {
		t.Fatalf("balances do not sum to zero: %v", balanceMap(balances))
	}
	got := balanceMap(balances)
	// Alice paid 10000, owes 3334+1000+500 = 4834 -> +5166
	// Bob paid 3000, owes 3333+1000 = 4333 -> -1333
	// Chloé paid 500, owes 3333+1000 = 4333 -> -3833
	if got[1] != 5166 || got[2] != -1333 || got[3] != -3833 {
		t.Fatalf("balances = %v", got)
	}
	if len(transfers) != 2 {
		t.Fatalf("transfers = %+v, want 2", transfers)
	}
	for _, tr := range transfers {
		if tr.ToMemberID != 1 {
			t.Fatalf("all transfers should go to Alice: %+v", transfers)
		}
	}
}

func TestComputeRecapNoExpenses(t *testing.T) {
	members := []Member{testMember(1, "Alice"), testMember(2, "Bob")}
	balances, transfers := ComputeRecap(members, nil)
	if len(balances) != 2 || len(transfers) != 0 {
		t.Fatalf("balances=%v transfers=%v", balances, transfers)
	}
	for _, b := range balances {
		if b.BalanceCents != 0 {
			t.Fatalf("unexpected balance: %+v", b)
		}
	}
}

func TestComputeRecapOnlyCreditor(t *testing.T) {
	members := []Member{testMember(1, "Alice")}
	balances, transfers := ComputeRecap(members, []Expense{testExpense(1000, 1, nil)})
	if len(balances) != 1 || balances[0].BalanceCents != 1000 {
		t.Fatalf("balances = %+v", balances)
	}
	if len(transfers) != 0 {
		t.Fatalf("transfers = %+v, want none", transfers)
	}
}
