package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

func TestMigrationBackfillsLegacyGiftIdeaRecipients(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy-ideas.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE schema_migrations (version TEXT PRIMARY KEY, applied_at TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"0001_init.sql",
		"0002_gift_visibility.sql",
		"0003_drop_gift_status.sql",
		"0004_gift_ideas.sql",
		"0005_shared_payers_recipients.sql",
	} {
		raw, err := migrationsFS.ReadFile("migrations/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(raw)); err != nil {
			t.Fatalf("apply legacy migration %s: %v", name, err)
		}
		if _, err := db.Exec(`INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)`, name, "2026-01-01T00:00:00Z"); err != nil {
			t.Fatal(err)
		}
	}
	for _, member := range []struct {
		id   int
		name string
	}{
		{1, "Alice"},
		{2, "Bob"},
	} {
		if _, err := db.Exec(
			`INSERT INTO members (id, name, color, role, active, created_at) VALUES (?, ?, ?, 'member', 1, ?)`,
			member.id, member.name, "#14532D", "2026-01-01T00:00:00Z",
		); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`
		INSERT INTO gift_ideas (id, title, recipient_member_id, created_by_member_id, created_at, updated_at)
		VALUES (7, 'Idée ancienne', 2, 1, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	idea, err := st.GetGiftIdea(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(idea.RecipientMemberIDs) != 1 || idea.RecipientMemberIDs[0] != 2 {
		t.Fatalf("backfilled idea recipients = %+v", idea.RecipientMemberIDs)
	}
	visible, err := st.ListGiftIdeas(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(visible) != 0 {
		t.Fatalf("backfilled idea should stay hidden from its recipient, got %+v", visible)
	}
}

func TestMigrationBackfillsLegacyExpensePayersAndRecipients(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE schema_migrations (version TEXT PRIMARY KEY, applied_at TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"0001_init.sql",
		"0002_gift_visibility.sql",
		"0003_drop_gift_status.sql",
		"0004_gift_ideas.sql",
	} {
		raw, err := migrationsFS.ReadFile("migrations/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(raw)); err != nil {
			t.Fatalf("apply legacy migration %s: %v", name, err)
		}
		if _, err := db.Exec(`INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)`, name, "2026-01-01T00:00:00Z"); err != nil {
			t.Fatal(err)
		}
	}
	for _, member := range []struct {
		id   int
		name string
	}{
		{1, "Alice"},
		{2, "Bob"},
	} {
		if _, err := db.Exec(
			`INSERT INTO members (id, name, color, role, active, created_at) VALUES (?, ?, ?, 'member', 1, ?)`,
			member.id, member.name, "#14532D", "2026-01-01T00:00:00Z",
		); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`
		INSERT INTO expenses (
			id, kind, title, amount_cents, payer_id, spent_on, recipient_member_id, created_at, updated_at
		) VALUES (10, 'gift', 'Cadeau ancien', 1001, 1, '2026-12-01', 2, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO expense_shares (expense_id, member_id, share_cents) VALUES (10, 1, 1001)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO expenses (
			id, kind, title, amount_cents, payer_id, spent_on, recipient_member_id, created_at, updated_at
		) VALUES (11, 'gift', 'Cadeau ancien partagé avec le destinataire', 500, 2, '2026-12-02', 2, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO expense_shares (expense_id, member_id, share_cents) VALUES (11, 2, 500)`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	expense, err := st.GetExpense(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(expense.PayerContributions) != 1 ||
		expense.PayerContributions[0].MemberID != 1 ||
		expense.PayerContributions[0].PaidCents != 1001 {
		t.Fatalf("backfilled payer contribution = %+v", expense.PayerContributions)
	}
	if len(expense.RecipientMemberIDs) != 1 || expense.RecipientMemberIDs[0] != 2 {
		t.Fatalf("backfilled recipients = %+v", expense.RecipientMemberIDs)
	}
	visible, err := st.ListExpenses(context.Background(), ExpenseFilter{Kind: "gift", ViewerID: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(visible) != 1 || visible[0].ID != 11 {
		t.Fatalf("recipient should see the legacy gift they already paid/participated in, got %+v", visible)
	}
}

func TestMigrationBackfillsReimbursementPaidOn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy-reimbursements.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE schema_migrations (version TEXT PRIMARY KEY, applied_at TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"0001_init.sql",
		"0002_gift_visibility.sql",
		"0003_drop_gift_status.sql",
		"0004_gift_ideas.sql",
		"0005_shared_payers_recipients.sql",
		"0006_gift_idea_recipients.sql",
		"0007_reimbursements.sql",
	} {
		raw, err := migrationsFS.ReadFile("migrations/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(raw)); err != nil {
			t.Fatalf("apply legacy migration %s: %v", name, err)
		}
		if _, err := db.Exec(`INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)`, name, "2026-01-01T00:00:00Z"); err != nil {
			t.Fatal(err)
		}
	}
	for _, member := range []struct {
		id   int
		name string
	}{
		{1, "Alice"},
		{2, "Bob"},
	} {
		if _, err := db.Exec(
			`INSERT INTO members (id, name, color, role, active, created_at) VALUES (?, ?, ?, 'member', 1, ?)`,
			member.id, member.name, "#14532D", "2026-01-01T00:00:00Z",
		); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`
		INSERT INTO reimbursements (id, from_member_id, to_member_id, amount_cents, created_by_member_id, created_at)
		VALUES (7, 2, 1, 500, 1, '2026-12-10T21:30:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	list, err := st.ListReimbursements(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].PaidOn != "2026-12-10" || list[0].Note != "" {
		t.Fatalf("backfilled reimbursement = %+v", list)
	}
}
