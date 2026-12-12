package store

import (
	"context"
	"errors"
	"testing"

	"github.com/Wolfx56/xmascount/internal/domain"
)

func TestReimbursementsCRUD(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	alice, err := st.CreateMember(ctx, domain.Member{Name: "Alice", Color: "#9E1B32", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	bob, err := st.CreateMember(ctx, domain.Member{Name: "Bob", Color: "#14532D", Active: true})
	if err != nil {
		t.Fatal(err)
	}

	created, err := st.CreateReimbursement(ctx, domain.Reimbursement{
		FromMemberID:      bob.ID,
		ToMemberID:        alice.ID,
		AmountCents:       1250,
		CreatedByMemberID: alice.ID,
	})
	if err != nil {
		t.Fatalf("CreateReimbursement: %v", err)
	}
	if created.ID == 0 || created.CreatedAt.IsZero() {
		t.Fatalf("created reimbursement = %+v", created)
	}

	second, err := st.CreateReimbursement(ctx, domain.Reimbursement{
		FromMemberID:      bob.ID,
		ToMemberID:        alice.ID,
		AmountCents:       750,
		CreatedByMemberID: bob.ID,
	})
	if err != nil {
		t.Fatalf("CreateReimbursement second: %v", err)
	}

	list, err := st.ListReimbursements(ctx)
	if err != nil {
		t.Fatalf("ListReimbursements: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("reimbursements = %+v, want two", list)
	}
	if list[0].ID != created.ID || list[1].ID != second.ID {
		t.Fatalf("reimbursements order = %+v", list)
	}
	if list[0].AmountCents != 1250 || list[0].FromMemberID != bob.ID || list[0].ToMemberID != alice.ID {
		t.Fatalf("reimbursement = %+v", list[0])
	}

	if err := st.DeleteReimbursement(ctx, created.ID); err != nil {
		t.Fatalf("DeleteReimbursement: %v", err)
	}
	if err := st.DeleteReimbursement(ctx, created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete error = %v, want ErrNotFound", err)
	}
	list, err = st.ListReimbursements(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != second.ID {
		t.Fatalf("reimbursements after delete = %+v", list)
	}
}
