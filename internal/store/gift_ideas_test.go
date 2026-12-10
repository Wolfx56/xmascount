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
	charlie, err := st.CreateMember(ctx, domain.Member{Name: "Charlie", Role: domain.RoleMember, Active: true})
	if err != nil {
		t.Fatal(err)
	}

	idea, err := st.CreateGiftIdea(ctx, domain.GiftIdea{
		Title:              "Écouteurs",
		URL:                "https://example.com/ecouteurs",
		Notes:              "Bluetooth",
		RecipientMemberIDs: []int64{bob.ID, charlie.ID},
		CreatedByMemberID:  alice.ID,
	})
	if err != nil {
		t.Fatalf("CreateGiftIdea: %v", err)
	}
	if idea.ID == 0 || idea.CreatedByMemberID != alice.ID || len(idea.RecipientMemberIDs) != 2 {
		t.Fatalf("unexpected idea: %+v", idea)
	}
	if idea.RecipientMemberID == nil || *idea.RecipientMemberID != idea.RecipientMemberIDs[0] {
		t.Fatalf("legacy recipient = %v, want first of %v", idea.RecipientMemberID, idea.RecipientMemberIDs)
	}

	for _, viewer := range []struct {
		name string
		id   int64
		want int
	}{
		{"alice", alice.ID, 1},
		{"bob", bob.ID, 0},
		{"charlie", charlie.ID, 0},
		{"nobody", 0, 1},
	} {
		visible, err := st.ListGiftIdeas(ctx, viewer.id)
		if err != nil || len(visible) != viewer.want {
			t.Fatalf("ListGiftIdeas(%s) = %+v, %v", viewer.name, visible, err)
		}
	}

	// The PATCH replaces the whole recipient list: removing the only recipient
	// makes the idea visible to them again.
	idea.RecipientMemberIDs = []int64{charlie.ID}
	updated, err := st.UpdateGiftIdea(ctx, idea.ID, idea)
	if err != nil || len(updated.RecipientMemberIDs) != 1 || updated.RecipientMemberIDs[0] != charlie.ID {
		t.Fatalf("UpdateGiftIdea = %+v, %v", updated, err)
	}
	visibleToBob, err := st.ListGiftIdeas(ctx, bob.ID)
	if err != nil || len(visibleToBob) != 1 {
		t.Fatalf("ListGiftIdeas(bob after update) = %+v, %v", visibleToBob, err)
	}

	// Clearing the list removes every member recipient.
	updated.RecipientMemberIDs = []int64{}
	updated, err = st.UpdateGiftIdea(ctx, idea.ID, updated)
	if err != nil || len(updated.RecipientMemberIDs) != 0 || updated.RecipientMemberID != nil {
		t.Fatalf("UpdateGiftIdea clear = %+v, %v", updated, err)
	}
	visibleToBob, err = st.ListGiftIdeas(ctx, bob.ID)
	if err != nil || len(visibleToBob) != 1 {
		t.Fatalf("ListGiftIdeas(bob after clear) = %+v, %v", visibleToBob, err)
	}

	updated.RecipientMemberIDs = []int64{}
	updated.RecipientName = "Mamie"
	updated, err = st.UpdateGiftIdea(ctx, idea.ID, updated)
	if err != nil || updated.RecipientName != "Mamie" || updated.RecipientMemberID != nil {
		t.Fatalf("UpdateGiftIdea free text = %+v, %v", updated, err)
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

func TestGiftIdeaRecipientNormalization(t *testing.T) {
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
	charlie, err := st.CreateMember(ctx, domain.Member{Name: "Charlie", Role: domain.RoleMember, Active: true})
	if err != nil {
		t.Fatal(err)
	}

	// The legacy single recipient is accepted and normalized into the list.
	idea, err := st.CreateGiftIdea(ctx, domain.GiftIdea{
		Title:             "Livre",
		RecipientMemberID: &bob.ID,
		CreatedByMemberID: alice.ID,
	})
	if err != nil {
		t.Fatalf("CreateGiftIdea legacy: %v", err)
	}
	if len(idea.RecipientMemberIDs) != 1 || idea.RecipientMemberIDs[0] != bob.ID {
		t.Fatalf("legacy recipient not normalized: %+v", idea)
	}

	// Recipients are sorted and duplicates are rejected by the domain.
	idea.RecipientMemberIDs = []int64{charlie.ID, bob.ID}
	sorted, err := st.UpdateGiftIdea(ctx, idea.ID, idea)
	if err != nil {
		t.Fatalf("UpdateGiftIdea: %v", err)
	}
	if len(sorted.RecipientMemberIDs) != 2 ||
		sorted.RecipientMemberIDs[0] != bob.ID ||
		sorted.RecipientMemberIDs[1] != charlie.ID {
		t.Fatalf("recipients not sorted: %+v", sorted.RecipientMemberIDs)
	}

	idea.RecipientMemberIDs = []int64{bob.ID, bob.ID}
	if _, err := st.UpdateGiftIdea(ctx, idea.ID, idea); err == nil {
		t.Fatal("duplicate recipients should be rejected")
	}
}
