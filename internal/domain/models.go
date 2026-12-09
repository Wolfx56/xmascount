// Package domain contains the business models and the pure calculation logic.
package domain

import "time"

// Member roles.
const (
	RoleAdmin  = "admin"
	RoleMember = "member"
)

// Expense kinds.
const (
	KindGift  = "gift"
	KindExtra = "extra"
)

// DefaultColors is the Christmas palette offered when creating a member.
var DefaultColors = []string{
	"#9E1B32", // rouge Noël
	"#14532D", // vert sapin
	"#C9A227", // doré
	"#7C3AED", // prune
	"#0F766E", // émeraude
	"#B45309", // cuivre
	"#1D4ED8", // bleu nuit
	"#9D174D", // framboise
}

// Member is a person taking part in Christmas.
type Member struct {
	ID             int64     `json:"id"`
	KeycloakSub    string    `json:"-"`
	Email          string    `json:"email"`
	Name           string    `json:"name"`
	Color          string    `json:"color"`
	Role           string    `json:"role"`
	Active         bool      `json:"active"`
	CreatedAt      time.Time `json:"createdAt"`
	KeycloakLinked bool      `json:"keycloakLinked"`
}

// IsAdmin reports whether the member can administer the family.
func (m Member) IsAdmin() bool { return m.Role == RoleAdmin }

// Expense is either a gift or an extra expense. Both feed the recap.
type Expense struct {
	ID                 int64               `json:"id"`
	Kind               string              `json:"kind"`
	Title              string              `json:"title"`
	AmountCents        int64               `json:"amountCents"`
	PayerID            int64               `json:"payerId"`
	PayerIDs           []int64             `json:"payerIds"`
	PayerContributions []PayerContribution `json:"payerContributions"`
	SpentOn            string              `json:"spentOn"`
	Category           string              `json:"category,omitempty"`
	Notes              string              `json:"notes,omitempty"`
	RecipientMemberID  *int64              `json:"recipientMemberId,omitempty"`
	RecipientMemberIDs []int64             `json:"recipientMemberIds"`
	RecipientName      string              `json:"recipientName,omitempty"`
	URL                string              `json:"url,omitempty"`
	HiddenFromIDs      []int64             `json:"hiddenFromMemberIds,omitempty"`
	Shares             []Share             `json:"shares"`
}

// HiddenFrom reports whether the gift is hidden from a recipient or an
// explicitly selected member.
func (e Expense) HiddenFrom(memberID int64) bool {
	for _, id := range e.RecipientMemberIDs {
		if id == memberID && !e.MemberInvolved(memberID) {
			return true
		}
	}
	if e.RecipientMemberID != nil && *e.RecipientMemberID == memberID && !e.MemberInvolved(memberID) {
		return true
	}
	for _, id := range e.HiddenFromIDs {
		if id == memberID {
			return true
		}
	}
	return false
}

// MemberInvolved reports whether a member paid or participates in the expense.
// This also preserves visibility of legacy gifts where the recipient was
// already a payer or participant before recipient-based hiding was introduced.
func (e Expense) MemberInvolved(memberID int64) bool {
	if e.PayerID == memberID {
		return true
	}
	for _, id := range e.PayerIDs {
		if id == memberID {
			return true
		}
	}
	for _, contribution := range e.PayerContributions {
		if contribution.MemberID == memberID {
			return true
		}
	}
	for _, share := range e.Shares {
		if share.MemberID == memberID {
			return true
		}
	}
	return false
}

// PayerContribution records the amount advanced by one member.
type PayerContribution struct {
	MemberID  int64 `json:"memberId"`
	PaidCents int64 `json:"paidCents"`
}

// Share is the amount a member owes for an expense.
type Share struct {
	MemberID   int64 `json:"memberId"`
	ShareCents int64 `json:"shareCents"`
}

// MealDay is a day section of the meal planning (24 December, 25 December...).
type MealDay struct {
	ID       int64  `json:"id"`
	Date     string `json:"date,omitempty"`
	Label    string `json:"label"`
	Position int    `json:"position"`
	Meals    []Meal `json:"meals"`
}

// Meal is a meal section inside a day (lunch, dinner...).
type Meal struct {
	ID       int64      `json:"id"`
	DayID    int64      `json:"dayId"`
	Label    string     `json:"label"`
	Time     string     `json:"time,omitempty"`
	Position int        `json:"position"`
	Items    []MealItem `json:"items"`
}

// MealItem is a dish brought or prepared by a member.
type MealItem struct {
	ID       int64  `json:"id"`
	MealID   int64  `json:"mealId"`
	Title    string `json:"title"`
	MemberID *int64 `json:"memberId,omitempty"`
	Note     string `json:"note,omitempty"`
	Done     bool   `json:"done"`
	Position int    `json:"position"`
}

// Balance is a member's position in the recap.
type Balance struct {
	MemberID     int64 `json:"memberId"`
	PaidCents    int64 `json:"paidCents"`
	OwedCents    int64 `json:"owedCents"`
	BalanceCents int64 `json:"balanceCents"`
}

// Transfer is a settlement proposed by the recap: From pays Amount to To.
type Transfer struct {
	FromMemberID int64 `json:"fromMemberId"`
	ToMemberID   int64 `json:"toMemberId"`
	AmountCents  int64 `json:"amountCents"`
}

// ColorForIndex picks a color from the default palette.
func ColorForIndex(i int) string {
	if len(DefaultColors) == 0 {
		return "#9E1B32"
	}
	if i < 0 {
		i = -i
	}
	return DefaultColors[i%len(DefaultColors)]
}
