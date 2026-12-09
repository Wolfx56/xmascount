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
		SpentOn: "2026-12-09", RecipientMemberID: &recipient,
		Shares: []domain.Share{{MemberID: alice.ID, ShareCents: 2499}},
	})
	if err != nil {
		t.Fatalf("CreateExpense: %v", err)
	}
	if created.ID == 0 || len(created.Shares) != 1 || created.RecipientMemberID == nil || *created.RecipientMemberID != bob.ID {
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
		SpentOn: "2026-12-10", RecipientName: "Mamie",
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

func TestExpenseVisibility(t *testing.T) {
	ctx := context.Background()
	st, alice, bob := expenseMembers(t)
	charlie, err := st.CreateMember(ctx, domain.Member{Name: "Charlie", Role: domain.RoleMember, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	recipient := bob.ID

	created, err := st.CreateExpense(ctx, domain.Expense{
		Kind: domain.KindGift, Title: "Cadeau surprise", AmountCents: 2000, PayerID: alice.ID,
		SpentOn: "2026-12-09", RecipientMemberID: &recipient, HiddenFromIDs: []int64{charlie.ID},
		Shares: []domain.Share{{MemberID: alice.ID, ShareCents: 2000}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(created.HiddenFromIDs) != 1 || created.HiddenFromIDs[0] != charlie.ID {
		t.Fatalf("hidden IDs = %+v", created.HiddenFromIDs)
	}

	hidden, err := st.ListExpenses(ctx, ExpenseFilter{Kind: domain.KindGift, ViewerID: charlie.ID})
	if err != nil || len(hidden) != 0 {
		t.Fatalf("Charlie should not see the gift: %+v, %v", hidden, err)
	}
	if recipientView, err := st.ListExpenses(ctx, ExpenseFilter{Kind: domain.KindGift, ViewerID: bob.ID}); err != nil || len(recipientView) != 0 {
		t.Fatalf("recipient should not see the gift: %+v, %v", recipientView, err)
	}
	visible, err := st.ListExpenses(ctx, ExpenseFilter{Kind: domain.KindGift, ViewerID: alice.ID})
	if err != nil || len(visible) != 1 {
		t.Fatalf("Alice should see the gift: %+v, %v", visible, err)
	}

	if _, err := st.UpdateExpense(ctx, created.ID, domain.Expense{
		Kind: domain.KindGift, Title: "Cadeau surprise", AmountCents: 2000, PayerID: alice.ID,
		SpentOn: "2026-12-09", RecipientName: "Mamie",
		Shares: []domain.Share{{MemberID: alice.ID, ShareCents: 2000}},
	}); err != nil {
		t.Fatal(err)
	}
	hiddenAgain, err := st.ListExpenses(ctx, ExpenseFilter{Kind: domain.KindGift, ViewerID: charlie.ID})
	if err != nil || len(hiddenAgain) != 1 {
		t.Fatalf("Charlie should see the gift after unhide: %+v, %v", hiddenAgain, err)
	}
}

func TestExpenseSharedPayersAndMultipleRecipients(t *testing.T) {
	ctx := context.Background()
	st, alice, bob := expenseMembers(t)
	charlie, err := st.CreateMember(ctx, domain.Member{Name: "Charlie", Role: domain.RoleMember, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	dana, err := st.CreateMember(ctx, domain.Member{Name: "Dana", Role: domain.RoleMember, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	created, err := st.CreateExpense(ctx, domain.Expense{
		Kind: domain.KindGift, Title: "Cadeau commun", AmountCents: 1501,
		PayerID: alice.ID, PayerIDs: []int64{alice.ID, bob.ID},
		SpentOn: "2026-12-09", RecipientMemberIDs: []int64{charlie.ID, dana.ID},
		Shares: []domain.Share{{MemberID: alice.ID, ShareCents: 1501}},
	})
	if err != nil {
		t.Fatalf("CreateExpense: %v", err)
	}
	if len(created.PayerContributions) != 2 ||
		created.PayerContributions[0].MemberID != alice.ID || created.PayerContributions[0].PaidCents != 751 ||
		created.PayerContributions[1].MemberID != bob.ID || created.PayerContributions[1].PaidCents != 750 {
		t.Fatalf("payer contributions = %+v", created.PayerContributions)
	}
	if len(created.RecipientMemberIDs) != 2 || created.RecipientMemberIDs[0] != charlie.ID || created.RecipientMemberIDs[1] != dana.ID {
		t.Fatalf("recipients = %+v", created.RecipientMemberIDs)
	}
	for _, viewerID := range []int64{charlie.ID, dana.ID} {
		view, err := st.ListExpenses(ctx, ExpenseFilter{Kind: domain.KindGift, ViewerID: viewerID})
		if err != nil || len(view) != 0 {
			t.Fatalf("recipient %d should not see gift, got %+v, err %v", viewerID, view, err)
		}
	}

	selfGift, err := st.CreateExpense(ctx, domain.Expense{
		Kind: domain.KindGift, Title: "Cadeau acheté pour soi", AmountCents: 500,
		PayerID: bob.ID, SpentOn: "2026-12-09", RecipientMemberIDs: []int64{bob.ID},
		Shares: []domain.Share{{MemberID: bob.ID, ShareCents: 500}},
	})
	if err != nil {
		t.Fatalf("CreateExpense for recipient who pays/participates: %v", err)
	}
	view, err := st.ListExpenses(ctx, ExpenseFilter{Kind: domain.KindGift, ViewerID: bob.ID})
	if err != nil || len(view) != 2 || view[0].ID != selfGift.ID {
		t.Fatalf("recipient who pays/participates should see both involved gifts, got %+v, err %v", view, err)
	}
}

func TestExpensesTableHasNoStatusColumn(t *testing.T) {
	st, _, _ := expenseMembers(t)
	var count int
	if err := st.db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('expenses') WHERE name = 'status'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("expenses.status still exists after migration 0003")
	}
}
