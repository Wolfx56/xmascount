package domain

import (
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

// GiftIdea is an idea for a future gift. It carries no amount, payer or share:
// it only becomes an expense once it is turned into a real gift.
//
// RecipientMemberIDs lists every member the idea is meant for. The legacy
// RecipientMemberID field keeps pointing at the first recipient so older
// clients and payloads stay valid.
type GiftIdea struct {
	ID                 int64     `json:"id"`
	Title              string    `json:"title"`
	URL                string    `json:"url,omitempty"`
	Notes              string    `json:"notes,omitempty"`
	RecipientMemberID  *int64    `json:"recipientMemberId,omitempty"`
	RecipientMemberIDs []int64   `json:"recipientMemberIds"`
	RecipientName      string    `json:"recipientName,omitempty"`
	CreatedByMemberID  int64     `json:"createdByMemberId,omitempty"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
}

// HiddenFrom reports whether the idea must be hidden from a member. An idea is
// always hidden from every member it is meant for so the surprise is preserved.
func (i GiftIdea) HiddenFrom(memberID int64) bool {
	for _, id := range i.RecipientMemberIDs {
		if id == memberID {
			return true
		}
	}
	return i.RecipientMemberID != nil && *i.RecipientMemberID == memberID
}

// ValidateGiftIdea applies the business rules of an idea.
func ValidateGiftIdea(idea GiftIdea) error {
	if strings.TrimSpace(idea.Title) == "" {
		return fmt.Errorf("le titre est obligatoire")
	}
	if utf8.RuneCountInString(idea.Title) > 120 {
		return fmt.Errorf("le titre ne peut pas dépasser 120 caractères")
	}
	if utf8.RuneCountInString(idea.Notes) > 2000 {
		return fmt.Errorf("les notes ne peuvent pas dépasser 2000 caractères")
	}

	hasRecipientMember := len(idea.RecipientMemberIDs) > 0 || (idea.RecipientMemberID != nil && *idea.RecipientMemberID > 0)
	hasRecipientName := strings.TrimSpace(idea.RecipientName) != ""
	if hasRecipientMember && hasRecipientName {
		return fmt.Errorf("choisissez un membre ou un destinataire libre, pas les deux")
	}
	seen := make(map[int64]bool, len(idea.RecipientMemberIDs))
	for _, id := range idea.RecipientMemberIDs {
		if id <= 0 || seen[id] {
			return fmt.Errorf("les destinataires doivent être des membres distincts")
		}
		seen[id] = true
	}
	if utf8.RuneCountInString(idea.RecipientName) > 120 {
		return fmt.Errorf("le destinataire ne peut pas dépasser 120 caractères")
	}

	if idea.URL != "" {
		if utf8.RuneCountInString(idea.URL) > 500 {
			return fmt.Errorf("l'URL ne peut pas dépasser 500 caractères")
		}
		parsed, err := url.Parse(idea.URL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return fmt.Errorf("l'URL doit commencer par http:// ou https://")
		}
	}
	return nil
}
