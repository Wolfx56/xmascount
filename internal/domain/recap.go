package domain

import "sort"

// ComputeRecap calculates each member's balance and a deterministic set of
// settlements. Balances are expressed in cents and always sum to zero.
//
// A member's balance is paid - owed:
//   - positive: the member advanced more than their share (creditor);
//   - negative: the member owes money (debtor).
func ComputeRecap(members []Member, expenses []Expense) ([]Balance, []Transfer) {
	paid := make(map[int64]int64, len(members))
	owed := make(map[int64]int64, len(members))
	seen := make(map[int64]bool, len(members))

	for _, m := range members {
		seen[m.ID] = true
	}

	for _, e := range expenses {
		contributions := e.PayerContributions
		if len(contributions) == 0 && len(e.PayerIDs) > 0 {
			contributions, _ = ComputeEqualPayerContributions(e.AmountCents, e.PayerIDs)
		}
		if len(contributions) == 0 {
			contributions = []PayerContribution{{MemberID: e.PayerID, PaidCents: e.AmountCents}}
		}
		for _, contribution := range contributions {
			paid[contribution.MemberID] += contribution.PaidCents
			seen[contribution.MemberID] = true
		}
		for _, s := range e.Shares {
			owed[s.MemberID] += s.ShareCents
			seen[s.MemberID] = true
		}
	}

	balances := make([]Balance, 0, len(seen))
	for id := range seen {
		b := Balance{
			MemberID:     id,
			PaidCents:    paid[id],
			OwedCents:    owed[id],
			BalanceCents: paid[id] - owed[id],
		}
		balances = append(balances, b)
	}
	sort.Slice(balances, func(i, j int) bool { return balances[i].MemberID < balances[j].MemberID })

	return balances, settle(balances)
}

type position struct {
	memberID int64
	amount   int64 // positive credit, negative debt
}

// settle matches the largest debtors with the largest creditors. This is a
// deterministic, near-minimal heuristic: it never creates more than n-1
// transfers and is easy to explain to the family.
func settle(balances []Balance) []Transfer {
	debtors := make([]position, 0)
	creditors := make([]position, 0)
	for _, b := range balances {
		switch {
		case b.BalanceCents < 0:
			debtors = append(debtors, position{memberID: b.MemberID, amount: -b.BalanceCents})
		case b.BalanceCents > 0:
			creditors = append(creditors, position{memberID: b.MemberID, amount: b.BalanceCents})
		}
	}
	sort.Slice(debtors, func(i, j int) bool {
		if debtors[i].amount == debtors[j].amount {
			return debtors[i].memberID < debtors[j].memberID
		}
		return debtors[i].amount > debtors[j].amount
	})
	sort.Slice(creditors, func(i, j int) bool {
		if creditors[i].amount == creditors[j].amount {
			return creditors[i].memberID < creditors[j].memberID
		}
		return creditors[i].amount > creditors[j].amount
	})

	transfers := make([]Transfer, 0)
	di, ci := 0, 0
	for di < len(debtors) && ci < len(creditors) {
		amount := debtors[di].amount
		if creditors[ci].amount < amount {
			amount = creditors[ci].amount
		}
		if amount > 0 {
			transfers = append(transfers, Transfer{
				FromMemberID: debtors[di].memberID,
				ToMemberID:   creditors[ci].memberID,
				AmountCents:  amount,
			})
		}
		debtors[di].amount -= amount
		creditors[ci].amount -= amount
		if debtors[di].amount == 0 {
			di++
		}
		if creditors[ci].amount == 0 {
			ci++
		}
	}
	return transfers
}
