package domain

import "sort"

// ComputeRecap calculates each member's residual balance and a deterministic
// set of settlements. Balances are expressed in cents and always sum to zero.
//
// A member's balance is paid - owed + reimbursed sent - reimbursed received:
//   - positive: the member is still owed money (creditor);
//   - negative: the member still owes money (debtor).
//
// Recorded reimbursements are payments that already happened; they are
// deducted from the initial positions so that only the remaining transfers are
// proposed.
func ComputeRecap(members []Member, expenses []Expense, reimbursements []Reimbursement) ([]Balance, []Transfer) {
	paid := make(map[int64]int64, len(members))
	owed := make(map[int64]int64, len(members))
	sent := make(map[int64]int64, len(reimbursements))
	received := make(map[int64]int64, len(reimbursements))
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

	for _, reimbursement := range reimbursements {
		sent[reimbursement.FromMemberID] += reimbursement.AmountCents
		received[reimbursement.ToMemberID] += reimbursement.AmountCents
		seen[reimbursement.FromMemberID] = true
		seen[reimbursement.ToMemberID] = true
	}

	balances := make([]Balance, 0, len(seen))
	for id := range seen {
		b := Balance{
			MemberID:                id,
			PaidCents:               paid[id],
			OwedCents:               owed[id],
			ReimbursedSentCents:     sent[id],
			ReimbursedReceivedCents: received[id],
			BalanceCents:            paid[id] - owed[id] + sent[id] - received[id],
		}
		balances = append(balances, b)
	}
	sort.Slice(balances, func(i, j int) bool { return balances[i].MemberID < balances[j].MemberID })

	return balances, settle(balances)
}

// CanReimburse reports whether a transfer of amountCents from fromID to toID is
// consistent with the current residual balances: the sender must still owe at
// least that amount and the receiver must still be owed at least that amount.
// This rejects duplicate submissions and stale suggestions once expenses or
// reimbursements have changed.
func CanReimburse(balances []Balance, fromID, toID, amountCents int64) bool {
	if amountCents <= 0 || fromID <= 0 || toID <= 0 || fromID == toID {
		return false
	}
	byID := make(map[int64]Balance, len(balances))
	for _, balance := range balances {
		byID[balance.MemberID] = balance
	}
	from, fromOK := byID[fromID]
	to, toOK := byID[toID]
	if !fromOK || !toOK {
		return false
	}
	if from.BalanceCents >= 0 || to.BalanceCents <= 0 {
		return false
	}
	return amountCents <= -from.BalanceCents && amountCents <= to.BalanceCents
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
