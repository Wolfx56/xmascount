package domain

import (
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Split modes for an expense.
const (
	SplitEqual  = "equal"
	SplitCustom = "custom"
)

// Expense categories for extra expenses.
const (
	CategoryDeco      = "deco"
	CategoryTransport = "transport"
	CategoryDrinks    = "drinks"
	CategoryPackaging = "packaging"
	CategoryOther     = "other"
)

// SplitInput is the client request for splitting an expense.
type SplitInput struct {
	Mode      string  `json:"mode"`
	MemberIDs []int64 `json:"memberIds,omitempty"`
	Shares    []Share `json:"shares,omitempty"`
}

// ValidCategory reports whether an extra expense category is supported.
func ValidCategory(category string) bool {
	switch category {
	case CategoryDeco, CategoryTransport, CategoryDrinks, CategoryPackaging, CategoryOther:
		return true
	default:
		return false
	}
}

// ComputeEqualShares divides amountCents equally between the participants.
// The remainder (0..n-1 cents) is distributed one cent at a time, starting
// with the payer when they participate, then by ascending member id.
func ComputeEqualShares(amountCents int64, participantIDs []int64, payerID int64) ([]Share, error) {
	if amountCents <= 0 {
		return nil, fmt.Errorf("le montant doit être supérieur à zéro")
	}
	ids := uniqueSortedParticipants(participantIDs, payerID)
	if len(ids) == 0 {
		return nil, fmt.Errorf("au moins un participant est requis")
	}
	if amountCents < int64(len(ids)) {
		return nil, fmt.Errorf("le montant est trop petit pour être réparti entre %d participants", len(ids))
	}

	base := amountCents / int64(len(ids))
	remainder := amountCents % int64(len(ids))
	shares := make([]Share, 0, len(ids))
	for _, id := range ids {
		cents := base
		if remainder > 0 {
			cents++
			remainder--
		}
		shares = append(shares, Share{MemberID: id, ShareCents: cents})
	}
	return shares, nil
}

// ValidateCustomShares validates explicit shares: unique members, non-negative
// amounts, at least one positive share and an exact sum.
func ValidateCustomShares(amountCents int64, shares []Share) ([]Share, error) {
	if amountCents <= 0 {
		return nil, fmt.Errorf("le montant doit être supérieur à zéro")
	}
	if len(shares) == 0 {
		return nil, fmt.Errorf("au moins un participant est requis")
	}

	seen := make(map[int64]bool, len(shares))
	total := int64(0)
	positive := false
	normalized := make([]Share, 0, len(shares))
	for _, share := range shares {
		if share.MemberID <= 0 {
			return nil, fmt.Errorf("participant invalide")
		}
		if seen[share.MemberID] {
			return nil, fmt.Errorf("un participant est présent plusieurs fois")
		}
		seen[share.MemberID] = true
		if share.ShareCents < 0 {
			return nil, fmt.Errorf("une part ne peut pas être négative")
		}
		if share.ShareCents > 0 {
			positive = true
		}
		total += share.ShareCents
		normalized = append(normalized, share)
	}
	if !positive {
		return nil, fmt.Errorf("au moins une part doit être supérieure à zéro")
	}
	if total != amountCents {
		return nil, fmt.Errorf("la somme des parts (%d centimes) ne correspond pas au montant (%d centimes)", total, amountCents)
	}
	sort.Slice(normalized, func(i, j int) bool { return normalized[i].MemberID < normalized[j].MemberID })
	return normalized, nil
}

// ResolveSplit computes or validates the shares according to the requested mode.
func ResolveSplit(amountCents int64, split SplitInput, payerID int64) ([]Share, error) {
	switch split.Mode {
	case SplitEqual:
		return ComputeEqualShares(amountCents, split.MemberIDs, payerID)
	case SplitCustom:
		return ValidateCustomShares(amountCents, split.Shares)
	default:
		return nil, fmt.Errorf("mode de répartition invalide")
	}
}

// ComputeEqualPayerContributions divides an expense equally between one or two
// payers. If the amount has an odd cent, the lower member ID receives it.
func ComputeEqualPayerContributions(amountCents int64, payerIDs []int64) ([]PayerContribution, error) {
	if amountCents <= 0 {
		return nil, fmt.Errorf("le montant doit être supérieur à zéro")
	}
	if len(payerIDs) == 0 || len(payerIDs) > 2 {
		return nil, fmt.Errorf("sélectionnez un ou deux payeurs")
	}
	ids := append([]int64(nil), payerIDs...)
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for i, id := range ids {
		if id <= 0 || (i > 0 && ids[i-1] == id) {
			return nil, fmt.Errorf("les payeurs doivent être des membres distincts")
		}
	}

	base := amountCents / int64(len(ids))
	remainder := amountCents % int64(len(ids))
	contributions := make([]PayerContribution, 0, len(ids))
	for _, id := range ids {
		paid := base
		if remainder > 0 {
			paid++
			remainder--
		}
		contributions = append(contributions, PayerContribution{MemberID: id, PaidCents: paid})
	}
	return contributions, nil
}

// ValidateExpense applies the business rules shared by gifts and extra expenses.
func ValidateExpense(expense Expense) error {
	if strings.TrimSpace(expense.Title) == "" {
		return fmt.Errorf("le titre est obligatoire")
	}
	if utf8.RuneCountInString(expense.Title) > 120 {
		return fmt.Errorf("le titre ne peut pas dépasser 120 caractères")
	}
	if expense.AmountCents <= 0 {
		return fmt.Errorf("le montant doit être supérieur à zéro")
	}
	payerIDs := expense.PayerIDs
	if len(payerIDs) == 0 && expense.PayerID > 0 {
		payerIDs = []int64{expense.PayerID}
	}
	if len(payerIDs) == 0 || len(payerIDs) > 2 {
		return fmt.Errorf("un ou deux payeurs sont requis")
	}
	payerSet := make(map[int64]bool, len(payerIDs))
	for _, id := range payerIDs {
		if id <= 0 || payerSet[id] {
			return fmt.Errorf("les payeurs doivent être des membres distincts")
		}
		payerSet[id] = true
	}
	if expense.PayerID > 0 && !payerSet[expense.PayerID] {
		return fmt.Errorf("le payeur principal doit faire partie des payeurs")
	}
	if len(expense.PayerContributions) > 0 {
		var paidTotal int64
		contributionIDs := make(map[int64]bool, len(expense.PayerContributions))
		for _, contribution := range expense.PayerContributions {
			if contribution.MemberID <= 0 || contributionIDs[contribution.MemberID] ||
				!payerSet[contribution.MemberID] || contribution.PaidCents < 0 {
				return fmt.Errorf("contribution de payeur invalide")
			}
			contributionIDs[contribution.MemberID] = true
			paidTotal += contribution.PaidCents
		}
		if len(contributionIDs) != len(payerSet) || paidTotal != expense.AmountCents {
			return fmt.Errorf("les contributions des payeurs doivent correspondre au montant")
		}
	}
	if _, err := time.Parse("2006-01-02", expense.SpentOn); err != nil {
		return fmt.Errorf("date invalide (format AAAA-MM-JJ attendu)")
	}
	if utf8.RuneCountInString(expense.Notes) > 2000 {
		return fmt.Errorf("les notes ne peuvent pas dépasser 2000 caractères")
	}

	switch expense.Kind {
	case KindGift:
		recipientIDs := expense.RecipientMemberIDs
		if len(recipientIDs) == 0 && expense.RecipientMemberID != nil && *expense.RecipientMemberID > 0 {
			recipientIDs = []int64{*expense.RecipientMemberID}
		}
		hasRecipientMember := len(recipientIDs) > 0
		hasRecipientName := strings.TrimSpace(expense.RecipientName) != ""
		if !hasRecipientMember && !hasRecipientName {
			return fmt.Errorf("le destinataire est obligatoire")
		}
		if hasRecipientMember && hasRecipientName {
			return fmt.Errorf("choisissez un membre ou un destinataire libre, pas les deux")
		}
		recipientSet := make(map[int64]bool, len(recipientIDs))
		for _, id := range recipientIDs {
			if id <= 0 || recipientSet[id] {
				return fmt.Errorf("les destinataires doivent être des membres distincts")
			}
			if payerSet[id] {
				return fmt.Errorf("un destinataire masqué ne peut pas être payeur")
			}
			recipientSet[id] = true
		}
		if expense.RecipientMemberID != nil && *expense.RecipientMemberID > 0 &&
			!recipientSet[*expense.RecipientMemberID] {
			return fmt.Errorf("le destinataire principal doit faire partie des destinataires")
		}
		if utf8.RuneCountInString(expense.RecipientName) > 120 {
			return fmt.Errorf("le destinataire ne peut pas dépasser 120 caractères")
		}
		if expense.URL != "" {
			if utf8.RuneCountInString(expense.URL) > 500 {
				return fmt.Errorf("l'URL ne peut pas dépasser 500 caractères")
			}
			parsed, err := url.Parse(expense.URL)
			if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
				return fmt.Errorf("l'URL doit commencer par http:// ou https://")
			}
		}
	case KindExtra:
		if !ValidCategory(expense.Category) {
			return fmt.Errorf("catégorie de frais invalide")
		}
	default:
		return fmt.Errorf("type de dépense invalide")
	}

	if len(expense.Shares) == 0 {
		return fmt.Errorf("au moins un participant est requis")
	}
	seen := make(map[int64]bool, len(expense.Shares))
	var total int64
	for _, share := range expense.Shares {
		if share.MemberID <= 0 || seen[share.MemberID] {
			return fmt.Errorf("répartition invalide")
		}
		if share.ShareCents < 0 {
			return fmt.Errorf("une part ne peut pas être négative")
		}
		seen[share.MemberID] = true
		if expense.Kind == KindGift {
			recipientIDs := expense.RecipientMemberIDs
			if len(recipientIDs) == 0 && expense.RecipientMemberID != nil {
				recipientIDs = []int64{*expense.RecipientMemberID}
			}
			for _, recipientID := range recipientIDs {
				if recipientID == share.MemberID {
					return fmt.Errorf("un destinataire masqué ne peut pas participer au financement")
				}
			}
		}
		total += share.ShareCents
	}
	if total != expense.AmountCents {
		return fmt.Errorf("la somme des parts ne correspond pas au montant")
	}
	return nil
}

func uniqueSortedParticipants(ids []int64, payerID int64) []int64 {
	seen := make(map[int64]bool, len(ids))
	unique := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		unique = append(unique, id)
	}
	sort.Slice(unique, func(i, j int) bool {
		if unique[i] == payerID {
			return true
		}
		if unique[j] == payerID {
			return false
		}
		return unique[i] < unique[j]
	})
	return unique
}
