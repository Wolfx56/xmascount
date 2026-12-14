package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Wolfx56/xmascount/internal/domain"
)

const selectReimbursement = `SELECT id, from_member_id, to_member_id, amount_cents,
	paid_on, note, created_by_member_id, created_at FROM reimbursements`

func scanReimbursement(row rowScanner) (domain.Reimbursement, error) {
	var (
		reimbursement domain.Reimbursement
		createdAt     string
	)
	if err := row.Scan(
		&reimbursement.ID, &reimbursement.FromMemberID, &reimbursement.ToMemberID,
		&reimbursement.AmountCents, &reimbursement.PaidOn, &reimbursement.Note,
		&reimbursement.CreatedByMemberID, &createdAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Reimbursement{}, ErrNotFound
		}
		return domain.Reimbursement{}, err
	}
	reimbursement.CreatedAt = parseTime(createdAt)
	return reimbursement, nil
}

// ListReimbursements returns recorded reimbursements in chronological order of
// the actual payment date, then by insertion order.
func (s *Store) ListReimbursements(ctx context.Context) ([]domain.Reimbursement, error) {
	rows, err := s.db.QueryContext(ctx, selectReimbursement+` ORDER BY paid_on, id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	reimbursements := make([]domain.Reimbursement, 0)
	for rows.Next() {
		reimbursement, err := scanReimbursement(rows)
		if err != nil {
			return nil, err
		}
		reimbursements = append(reimbursements, reimbursement)
	}
	return reimbursements, rows.Err()
}

// CreateReimbursement records a completed payment between two members. When no
// payment date is supplied, the current day is used.
func (s *Store) CreateReimbursement(ctx context.Context, reimbursement domain.Reimbursement) (domain.Reimbursement, error) {
	if reimbursement.CreatedAt.IsZero() {
		reimbursement.CreatedAt = now()
	}
	if reimbursement.PaidOn == "" {
		reimbursement.PaidOn = time.Now().Format("2006-01-02")
	}
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO reimbursements (from_member_id, to_member_id, amount_cents, paid_on, note, created_by_member_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		reimbursement.FromMemberID, reimbursement.ToMemberID, reimbursement.AmountCents,
		reimbursement.PaidOn, reimbursement.Note,
		reimbursement.CreatedByMemberID, formatTime(reimbursement.CreatedAt),
	)
	if err != nil {
		return domain.Reimbursement{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.Reimbursement{}, err
	}
	reimbursement.ID = id
	return reimbursement, nil
}

// DeleteReimbursement removes a recorded reimbursement, for example after a
// mistaken click. It returns ErrNotFound when the identifier is unknown.
func (s *Store) DeleteReimbursement(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM reimbursements WHERE id = ?`, id)
	if err != nil {
		return err
	}
	deleted, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if deleted == 0 {
		return ErrNotFound
	}
	return nil
}
