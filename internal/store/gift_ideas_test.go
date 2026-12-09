package store

import (
	"context"
	"errors"
	"testing"

	"github.com/Wolfx56/xmascount/internal/domain"
)

func TestGiftIdeasCRUDAndVisibility(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	alice, err := st.CreateMember(ctx, domain.Member{Name: "Alice", Role: domain.RoleAdmin, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	bob, err := st.CreateMember(ctx, domain.Member{Name: "Bob", Role: domain.RoleMember, Active: true})
	if err != nil {
		t.Fatal(err)
	}

	idea, err := st.CreateGiftIdea(ctx, domain.GiftIdea{
		Title:             "Écouteurs",
		URL:               "https://example.com/ecouteurs",
		Notes:             "Bluetooth",
		RecipientMemberID: &bob.ID,
		CreatedByMemberID: alice.ID,
	})
	if err != nil {
		t.Fatalf("CreateGiftIdea: %v", err)
	}
	if idea.ID == 0 || idea.CreatedByMemberID != alice.ID || idea.RecipientMemberID == nil {
		t.Fatalf("unexpected idea: %+v", idea)
	}

	visibleToAlice, err := st.ListGiftIdeas(ctx, alice.ID)
	if err != nil || len(visibleToAlice) != 1 {
		t.Fatalf("ListGiftIdeas(alice) = %+v, %v", visibleToAlice, err)
	}
	visibleToBob, err := st.ListGiftIdeas(ctx, bob.ID)
	if err != nil || len(visibleToBob) != 0 {
		t.Fatalf("ListGiftIdeas(bob) = %+v, %v", visibleToBob, err)
	}
	unfiltered, err := st.ListGiftIdeas(ctx, 0)
	if err != nil || len(unfiltered) != 1 {
		t.Fatalf("ListGiftIdeas(unfiltered) = %+v, %v", unfiltered, err)
	}

	idea.Title = "Écouteurs sans fil"
	idea.Notes = "Noir"
	idea.RecipientMemberID = nil
	idea.RecipientName = "Mamie"
	updated, err := st.UpdateGiftIdea(ctx, idea.ID, idea)
	if err != nil || updated.Title != "Écouteurs sans fil" || updated.RecipientName != "Mamie" || updated.RecipientMemberID != nil {
		t.Fatalf("UpdateGiftIdea = %+v, %v", updated, err)
	}

	if err := st.DeleteGiftIdea(ctx, idea.ID); err != nil {
		t.Fatalf("DeleteGiftIdea: %v", err)
	}
	if _, err := st.GetGiftIdea(ctx, idea.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetGiftIdea after delete = %v, want ErrNotFound", err)
	}
	if err := st.DeleteGiftIdea(ctx, idea.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("DeleteGiftIdea twice = %v, want ErrNotFound", err)
	}
}
