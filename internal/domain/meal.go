package domain

import "fmt"

// ResolveMealItemShares computes or validates the shares of a priced meal item.
// The assigned member advances the price. A zero amount means no price and
// produces no shares, so the member may stay unassigned.
func ResolveMealItemShares(amountCents int64, split SplitInput, memberID *int64) ([]Share, error) {
	if amountCents < 0 {
		return nil, fmt.Errorf("le prix ne peut pas être négatif")
	}
	if amountCents == 0 {
		return []Share{}, nil
	}
	if memberID == nil || *memberID <= 0 {
		return nil, fmt.Errorf("sélectionnez le membre qui s’occupe du plat pour indiquer un prix")
	}
	return ResolveSplit(amountCents, split, *memberID)
}

// ValidateMealItem checks the optional price and shares of a dish.
func ValidateMealItem(item MealItem) error {
	if item.AmountCents < 0 {
		return fmt.Errorf("le prix ne peut pas être négatif")
	}
	if item.AmountCents == 0 {
		if len(item.Shares) != 0 {
			return fmt.Errorf("un plat sans prix ne doit pas avoir de répartition")
		}
		return nil
	}
	if item.MemberID == nil || *item.MemberID <= 0 {
		return fmt.Errorf("sélectionnez le membre qui s’occupe du plat pour indiquer un prix")
	}
	if len(item.Shares) == 0 {
		return fmt.Errorf("au moins un participant est requis")
	}
	seen := make(map[int64]bool, len(item.Shares))
	var total int64
	for _, share := range item.Shares {
		if share.MemberID <= 0 || seen[share.MemberID] {
			return fmt.Errorf("répartition invalide")
		}
		if share.ShareCents < 0 {
			return fmt.Errorf("une part ne peut pas être négative")
		}
		seen[share.MemberID] = true
		total += share.ShareCents
	}
	if total != item.AmountCents {
		return fmt.Errorf("la somme des parts ne correspond pas au montant")
	}
	return nil
}

// MealItemExpenses converts priced dishes into synthetic expense entries so
// ComputeRecap includes meals in the global balances and settlements.
func MealItemExpenses(days []MealDay) []Expense {
	expenses := make([]Expense, 0)
	for _, day := range days {
		for _, meal := range day.Meals {
			for _, item := range meal.Items {
				if item.AmountCents <= 0 || item.MemberID == nil || *item.MemberID <= 0 {
					continue
				}
				payerID := *item.MemberID
				expenses = append(expenses, Expense{
					Kind:        KindMeal,
					Title:       item.Title,
					AmountCents: item.AmountCents,
					PayerID:     payerID,
					PayerIDs:    []int64{payerID},
					PayerContributions: []PayerContribution{
						{MemberID: payerID, PaidCents: item.AmountCents},
					},
					Shares: append([]Share{}, item.Shares...),
				})
			}
		}
	}
	return expenses
}
