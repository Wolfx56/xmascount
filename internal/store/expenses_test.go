package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/Wolfx56/xmascount/internal/domain"
)

func expenseMembers(t *testing.T) (*Store, domain.Member, domain.Member) {
	t.Helper()
	st, err := Open(filepath.Join(t.TempDir(), "expenses.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	alice, err := st.CreateMember(ctx, domain.Member{Name: "Alice", Role: domain.RoleAdmin, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	bob, err := st.CreateMember(ctx, domain.Member{Name: "Bob", Role: domain.RoleMember, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	return st, alice, bob
}

func TestExpenseCRUD(t *testing.T) {
	ctx := context.Background()
	st, alice, bob := expenseMembers(t)
	recipient := bob.ID

	created, err := st.CreateExpense(ctx, domain.Expense{
		Kind: domain.KindGift, Title: "Coffret thé", AmountCents: 2499, PayerID: alice.ID,
		SpentOn: "2026-12-09", Status: domain.GiftBought, RecipientMemberID: &recipient,
		Shares: []domain.Share{{MemberID: alice.ID, ShareCents: 1250}, {MemberID: bob.ID, ShareCents: 1249}},
	})
	if err != nil {
		t.Fatalf("CreateExpense: %v", err)
	}
	if created.ID == 0 || len(created.Shares) != 2 || created.RecipientMemberID == nil || *created.RecipientMemberID != bob.ID {
		t.Fatalf("created = %+v", created)
	}

	got, err := st.GetExpense(ctx, created.ID)
	if err != nil || got.Title != "Coffret thé" {
		t.Fatalf("GetExpense = %+v, %v", got, err)
	}

	list, err := st.ListExpenses(ctx, ExpenseFilter{Kind: domain.KindGift})
	if err != nil || len(list) != 1 {
		t.Fatalf("ListExpenses = %+v, %v", list, err)
	}
	if other, err := st.ListExpenses(ctx, ExpenseFilter{Kind: domain.KindExtra}); err != nil || len(other) != 0 {
		t.Fatalf("extra list = %+v, %v", other, err)
	}

	updated, err := st.UpdateExpense(ctx, created.ID, domain.Expense{
		Kind: domain.KindGift, Title: "Coffret thé premium", AmountCents: 3000, PayerID: bob.ID,
		SpentOn: "2026-12-10", Status: domain.GiftWrapped, RecipientName: "Mamie",
		Shares: []domain.Share{{MemberID: alice.ID, ShareCents: 1500}, {MemberID: bob.ID, ShareCents: 1500}},
	})
	if err != nil {
		t.Fatalf("UpdateExpense: %v", err)
	}
	if updated.Title != "Coffret thé premium" || updated.AmountCents != 3000 || updated.RecipientMemberID != nil || updated.RecipientName != "Mamie" {
		t.Fatalf("updated = %+v", updated)
	}

	if err := st.DeleteExpense(ctx, created.ID); err != nil {
		t.Fatalf("DeleteExpense: %v", err)
	}
	if _, err := st.GetExpense(ctx, created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetExpense after delete = %v, want ErrNotFound", err)
	}
}

func TestExpenseRejectsInvalidShares(t *testing.T) {
	ctx := context.Background()
	st, alice, _ := expenseMembers(t)
	_, err := st.CreateExpense(ctx, domain.Expense{
		Kind: domain.KindExtra, Title: "Sapin", AmountCents: 1000, PayerID: alice.ID,
		SpentOn: "2026-12-10", Category: domain.CategoryDeco,
		Shares: []domain.Share{{MemberID: alice.ID, ShareCents: 900}},
	})
	if !errors.Is(err, ErrInvalidShares) {
		t.Fatalf("error = %v, want ErrInvalidShares", err)
	}
}

func TestExpenseListCategoryFilter(t *testing.T) {
	ctx := context.Background()
	st, alice, _ := expenseMembers(t)
	shares := []domain.Share{{MemberID: alice.ID, ShareCents: 1000}}

	if _, err := st.CreateExpense(ctx, domain.Expense{
		Kind: domain.KindExtra, Title: "Déco", AmountCents: 1000, PayerID: alice.ID,
		SpentOn: "2026-12-10", Category: domain.CategoryDeco, Shares: shares,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateExpense(ctx, domain.Expense{
		Kind: domain.KindExtra, Title: "Train", AmountCents: 1000, PayerID: alice.ID,
		SpentOn: "2026-12-11", Category: domain.CategoryTransport, Shares: shares,
	}); err != nil {
		t.Fatal(err)
	}

	deco, err := st.ListExpenses(ctx, ExpenseFilter{Kind: domain.KindExtra, Category: domain.CategoryDeco})
	if err != nil || len(deco) != 1 || deco[0].Title != "Déco" {
		t.Fatalf("deco list = %+v, %v", deco, err)
	}
}
