package store

import (
	"context"
	"errors"
	"testing"
	"time"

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

func TestReimbursementPaidOnAndNote(t *testing.T) {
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

	first, err := st.CreateReimbursement(ctx, domain.Reimbursement{
		FromMemberID:      bob.ID,
		ToMemberID:        alice.ID,
		AmountCents:       500,
		PaidOn:            "2020-01-02",
		Note:              "Virement Lydia",
		CreatedByMemberID: alice.ID,
	})
	if err != nil {
		t.Fatalf("CreateReimbursement: %v", err)
	}
	if first.PaidOn != "2020-01-02" || first.Note != "Virement Lydia" {
		t.Fatalf("created reimbursement = %+v", first)
	}

	second, err := st.CreateReimbursement(ctx, domain.Reimbursement{
		FromMemberID:      bob.ID,
		ToMemberID:        alice.ID,
		AmountCents:       250,
		PaidOn:            "2020-01-01",
		CreatedByMemberID: bob.ID,
	})
	if err != nil {
		t.Fatalf("CreateReimbursement second: %v", err)
	}

	today := time.Now().Format("2006-01-02")
	third, err := st.CreateReimbursement(ctx, domain.Reimbursement{
		FromMemberID:      bob.ID,
		ToMemberID:        alice.ID,
		AmountCents:       100,
		CreatedByMemberID: bob.ID,
	})
	if err != nil {
		t.Fatalf("CreateReimbursement third: %v", err)
	}
	if third.PaidOn != today {
		t.Fatalf("default paid on = %q, want %q", third.PaidOn, today)
	}

	list, err := st.ListReimbursements(ctx)
	if err != nil {
		t.Fatalf("ListReimbursements: %v", err)
	}
	if len(list) != 3 || list[0].ID != second.ID || list[1].ID != first.ID || list[2].ID != third.ID {
		t.Fatalf("reimbursements order = %+v", list)
	}
	if list[1].Note != "Virement Lydia" || list[1].PaidOn != "2020-01-02" {
		t.Fatalf("reimbursement details = %+v", list[1])
	}
}
