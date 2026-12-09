package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/Wolfx56/xmascount/internal/domain"
)

const selectExpense = `SELECT id, kind, title, amount_cents, payer_id, spent_on,
	COALESCE(category, ''), COALESCE(notes, ''), recipient_member_id,
	COALESCE(recipient_name, ''), COALESCE(url, '')
	FROM expenses`

// ExpenseFilter narrows the expense list. ViewerID filters out gifts hidden
// from that member; zero disables the visibility filter.
type ExpenseFilter struct {
	Kind     string
	Category string
	ViewerID int64
}

func scanExpense(row rowScanner) (domain.Expense, error) {
	var (
		expense   domain.Expense
		recipient sql.NullInt64
	)
	if err := row.Scan(
		&expense.ID, &expense.Kind, &expense.Title, &expense.AmountCents, &expense.PayerID,
		&expense.SpentOn, &expense.Category, &expense.Notes, &recipient,
		&expense.RecipientName, &expense.URL,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Expense{}, ErrNotFound
		}
		return domain.Expense{}, err
	}
	if recipient.Valid {
		id := recipient.Int64
		expense.RecipientMemberID = &id
	}
	return expense, nil
}

// GetExpense loads an expense with its shares.
func (s *Store) GetExpense(ctx context.Context, id int64) (domain.Expense, error) {
	expense, err := scanExpense(s.db.QueryRowContext(ctx, selectExpense+` WHERE id = ?`, id))
	if err != nil {
		return domain.Expense{}, err
	}
	if err := s.loadExpenseRelations(ctx, &expense); err != nil {
		return domain.Expense{}, err
	}
	shares, err := s.listShares(ctx, id)
	if err != nil {
		return domain.Expense{}, err
	}
	expense.Shares = shares
	hidden, err := s.listHiddenMembers(ctx, id)
	if err != nil {
		return domain.Expense{}, err
	}
	expense.HiddenFromIDs = hidden
	return expense, nil
}

// ListExpenses returns expenses matching the filter, newest first.
func (s *Store) ListExpenses(ctx context.Context, filter ExpenseFilter) ([]domain.Expense, error) {
	conditions := make([]string, 0, 2)
	args := make([]any, 0, 2)
	if filter.Kind != "" {
		conditions = append(conditions, "kind = ?")
		args = append(args, filter.Kind)
	}
	if filter.Category != "" {
		conditions = append(conditions, "category = ?")
		args = append(args, filter.Category)
	}
	if filter.ViewerID > 0 {
		conditions = append(conditions, `NOT EXISTS (
			SELECT 1 FROM expense_hidden_members h
			WHERE h.expense_id = expenses.id AND h.member_id = ?
		) AND NOT EXISTS (
			SELECT 1 FROM expense_recipients r
			WHERE r.expense_id = expenses.id AND r.member_id = ?
			AND NOT EXISTS (
				SELECT 1 FROM expense_payers p
				WHERE p.expense_id = r.expense_id AND p.member_id = r.member_id
			)
			AND NOT EXISTS (
				SELECT 1 FROM expense_shares s
				WHERE s.expense_id = r.expense_id AND s.member_id = r.member_id
			)
		)`)
		args = append(args, filter.ViewerID, filter.ViewerID)
	}

	query := selectExpense
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY spent_on DESC, id DESC"

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	expenses := make([]domain.Expense, 0)
	for rows.Next() {
		expense, err := scanExpense(rows)
		if err != nil {
			return nil, err
		}
		expenses = append(expenses, expense)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	for i := range expenses {
		if err := s.loadExpenseRelations(ctx, &expenses[i]); err != nil {
			return nil, err
		}
		shares, err := s.listShares(ctx, expenses[i].ID)
		if err != nil {
			return nil, err
		}
		expenses[i].Shares = shares
		hidden, err := s.listHiddenMembers(ctx, expenses[i].ID)
		if err != nil {
			return nil, err
		}
		expenses[i].HiddenFromIDs = hidden
	}
	return expenses, nil
}

func (s *Store) loadExpenseRelations(ctx context.Context, expense *domain.Expense) error {
	contributions, err := s.listPayerContributions(ctx, expense.ID)
	if err != nil {
		return err
	}
	expense.PayerContributions = contributions
	expense.PayerIDs = make([]int64, 0, len(contributions))
	for _, contribution := range contributions {
		expense.PayerIDs = append(expense.PayerIDs, contribution.MemberID)
	}

	recipients, err := s.listRecipientIDs(ctx, expense.ID)
	if err != nil {
		return err
	}
	expense.RecipientMemberIDs = recipients
	if len(recipients) > 0 {
		id := recipients[0]
		expense.RecipientMemberID = &id
	} else {
		expense.RecipientMemberID = nil
	}
	return nil
}

func (s *Store) listPayerContributions(ctx context.Context, expenseID int64) ([]domain.PayerContribution, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT member_id, paid_cents FROM expense_payers WHERE expense_id = ? ORDER BY member_id`, expenseID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	contributions := make([]domain.PayerContribution, 0, 2)
	for rows.Next() {
		var contribution domain.PayerContribution
		if err := rows.Scan(&contribution.MemberID, &contribution.PaidCents); err != nil {
			return nil, err
		}
		contributions = append(contributions, contribution)
	}
	return contributions, rows.Err()
}

func (s *Store) listRecipientIDs(ctx context.Context, expenseID int64) ([]int64, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT member_id FROM expense_recipients WHERE expense_id = ? ORDER BY member_id`, expenseID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *Store) listShares(ctx context.Context, expenseID int64) ([]domain.Share, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT member_id, share_cents FROM expense_shares WHERE expense_id = ? ORDER BY member_id`, expenseID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	shares := make([]domain.Share, 0)
	for rows.Next() {
		var share domain.Share
		if err := rows.Scan(&share.MemberID, &share.ShareCents); err != nil {
			return nil, err
		}
		shares = append(shares, share)
	}
	return shares, rows.Err()
}

func (s *Store) listHiddenMembers(ctx context.Context, expenseID int64) ([]int64, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT member_id FROM expense_hidden_members WHERE expense_id = ? ORDER BY member_id`, expenseID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func validateShares(amountCents int64, shares []domain.Share) error {
	if len(shares) == 0 {
		return ErrInvalidShares
	}
	seen := make(map[int64]bool, len(shares))
	var total int64
	for _, share := range shares {
		if share.MemberID <= 0 || share.ShareCents < 0 || seen[share.MemberID] {
			return ErrInvalidShares
		}
		seen[share.MemberID] = true
		total += share.ShareCents
	}
	if total != amountCents {
		return ErrInvalidShares
	}
	return nil
}

// CreateExpense inserts an expense and its shares in a single transaction.
func (s *Store) CreateExpense(ctx context.Context, expense domain.Expense) (domain.Expense, error) {
	expense, err := normalizeExpenseRelations(expense)
	if err != nil {
		return domain.Expense{}, err
	}
	if err := validateShares(expense.AmountCents, expense.Shares); err != nil {
		return domain.Expense{}, err
	}
	if err := domain.ValidateExpense(expense); err != nil {
		return domain.Expense{}, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Expense{}, err
	}
	defer func() { _ = tx.Rollback() }()

	timestamp := formatTime(now())
	res, err := tx.ExecContext(ctx, `
		INSERT INTO expenses (
			kind, title, amount_cents, payer_id, spent_on, category, notes,
			recipient_member_id, recipient_name, url, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		expense.Kind, strings.TrimSpace(expense.Title), expense.AmountCents, expense.PayerID,
		expense.SpentOn, nullIfEmpty(expense.Category), nullIfEmpty(expense.Notes),
		nullInt64Ptr(expense.RecipientMemberID), nullIfEmpty(expense.RecipientName),
		nullIfEmpty(expense.URL), timestamp, timestamp)
	if err != nil {
		return domain.Expense{}, fmt.Errorf("insert expense: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.Expense{}, err
	}
	if err := insertShares(ctx, tx, id, expense.Shares); err != nil {
		return domain.Expense{}, err
	}
	if err := insertPayerContributions(ctx, tx, id, expense.PayerContributions); err != nil {
		return domain.Expense{}, err
	}
	if err := insertRecipients(ctx, tx, id, expense.RecipientMemberIDs); err != nil {
		return domain.Expense{}, err
	}
	if err := insertHiddenMembers(ctx, tx, id, expense.HiddenFromIDs); err != nil {
		return domain.Expense{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Expense{}, err
	}
	return s.GetExpense(ctx, id)
}

// UpdateExpense replaces the editable fields and the shares of an expense.
func (s *Store) UpdateExpense(ctx context.Context, id int64, expense domain.Expense) (domain.Expense, error) {
	expense, err := normalizeExpenseRelations(expense)
	if err != nil {
		return domain.Expense{}, err
	}
	if err := validateShares(expense.AmountCents, expense.Shares); err != nil {
		return domain.Expense{}, err
	}
	if err := domain.ValidateExpense(expense); err != nil {
		return domain.Expense{}, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Expense{}, err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `
		UPDATE expenses SET
			title = ?, amount_cents = ?, payer_id = ?, spent_on = ?, category = ?, notes = ?,
			recipient_member_id = ?, recipient_name = ?, url = ?, updated_at = ?
		WHERE id = ?`,
		strings.TrimSpace(expense.Title), expense.AmountCents, expense.PayerID, expense.SpentOn,
		nullIfEmpty(expense.Category), nullIfEmpty(expense.Notes),
		nullInt64Ptr(expense.RecipientMemberID), nullIfEmpty(expense.RecipientName),
		nullIfEmpty(expense.URL), formatTime(now()), id)
	if err != nil {
		return domain.Expense{}, fmt.Errorf("update expense: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return domain.Expense{}, err
	}
	if affected == 0 {
		return domain.Expense{}, ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM expense_shares WHERE expense_id = ?`, id); err != nil {
		return domain.Expense{}, err
	}
	if err := insertShares(ctx, tx, id, expense.Shares); err != nil {
		return domain.Expense{}, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM expense_payers WHERE expense_id = ?`, id); err != nil {
		return domain.Expense{}, err
	}
	if err := insertPayerContributions(ctx, tx, id, expense.PayerContributions); err != nil {
		return domain.Expense{}, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM expense_recipients WHERE expense_id = ?`, id); err != nil {
		return domain.Expense{}, err
	}
	if err := insertRecipients(ctx, tx, id, expense.RecipientMemberIDs); err != nil {
		return domain.Expense{}, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM expense_hidden_members WHERE expense_id = ?`, id); err != nil {
		return domain.Expense{}, err
	}
	if err := insertHiddenMembers(ctx, tx, id, expense.HiddenFromIDs); err != nil {
		return domain.Expense{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Expense{}, err
	}
	return s.GetExpense(ctx, id)
}

func normalizeExpenseRelations(expense domain.Expense) (domain.Expense, error) {
	payerIDs := append([]int64(nil), expense.PayerIDs...)
	if len(payerIDs) == 0 && expense.PayerID > 0 {
		payerIDs = []int64{expense.PayerID}
	}
	if len(payerIDs) == 0 || len(payerIDs) > 2 {
		return domain.Expense{}, fmt.Errorf("un ou deux payeurs sont requis")
	}
	if expense.PayerID == 0 {
		expense.PayerID = payerIDs[0]
	}
	foundPrimary := false
	for _, id := range payerIDs {
		if id == expense.PayerID {
			foundPrimary = true
		}
	}
	if !foundPrimary {
		return domain.Expense{}, fmt.Errorf("le payeur principal doit faire partie des payeurs")
	}
	contributions, err := domain.ComputeEqualPayerContributions(expense.AmountCents, payerIDs)
	if err != nil {
		return domain.Expense{}, err
	}
	expense.PayerContributions = contributions
	expense.PayerIDs = make([]int64, 0, len(contributions))
	for _, contribution := range contributions {
		expense.PayerIDs = append(expense.PayerIDs, contribution.MemberID)
	}

	recipientIDs := append([]int64(nil), expense.RecipientMemberIDs...)
	if len(recipientIDs) == 0 && expense.RecipientMemberID != nil && *expense.RecipientMemberID > 0 {
		recipientIDs = []int64{*expense.RecipientMemberID}
	}
	if expense.Kind != domain.KindGift && len(recipientIDs) > 0 {
		return domain.Expense{}, fmt.Errorf("les destinataires ne s'appliquent qu'aux cadeaux")
	}
	if len(recipientIDs) > 0 {
		seen := make(map[int64]bool, len(recipientIDs))
		for _, id := range recipientIDs {
			if id <= 0 || seen[id] {
				return domain.Expense{}, fmt.Errorf("les destinataires doivent être des membres distincts")
			}
			seen[id] = true
		}
	}
	sort.Slice(recipientIDs, func(i, j int) bool { return recipientIDs[i] < recipientIDs[j] })
	expense.RecipientMemberIDs = recipientIDs
	if len(recipientIDs) > 0 {
		id := recipientIDs[0]
		expense.RecipientMemberID = &id
	} else {
		expense.RecipientMemberID = nil
	}
	return expense, nil
}

// DeleteExpense removes an expense; its shares and visibility rows cascade.
func (s *Store) DeleteExpense(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM expenses WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func insertShares(ctx context.Context, tx *sql.Tx, expenseID int64, shares []domain.Share) error {
	for _, share := range shares {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO expense_shares (expense_id, member_id, share_cents) VALUES (?, ?, ?)`,
			expenseID, share.MemberID, share.ShareCents); err != nil {
			return fmt.Errorf("insert expense share: %w", err)
		}
	}
	return nil
}

func insertPayerContributions(ctx context.Context, tx *sql.Tx, expenseID int64, contributions []domain.PayerContribution) error {
	for _, contribution := range contributions {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO expense_payers (expense_id, member_id, paid_cents) VALUES (?, ?, ?)`,
			expenseID, contribution.MemberID, contribution.PaidCents); err != nil {
			return fmt.Errorf("insert expense payer: %w", err)
		}
	}
	return nil
}

func insertRecipients(ctx context.Context, tx *sql.Tx, expenseID int64, memberIDs []int64) error {
	for _, memberID := range memberIDs {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO expense_recipients (expense_id, member_id) VALUES (?, ?)`,
			expenseID, memberID); err != nil {
			return fmt.Errorf("insert expense recipient: %w", err)
		}
	}
	return nil
}

func insertHiddenMembers(ctx context.Context, tx *sql.Tx, expenseID int64, memberIDs []int64) error {
	for _, memberID := range memberIDs {
		if _, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO expense_hidden_members (expense_id, member_id) VALUES (?, ?)`,
			expenseID, memberID); err != nil {
			return fmt.Errorf("insert expense hidden member: %w", err)
		}
	}
	return nil
}
