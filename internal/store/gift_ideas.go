package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Wolfx56/xmascount/internal/domain"
)

const selectGiftIdea = `SELECT id, title, COALESCE(url, ''), COALESCE(notes, ''),
	recipient_member_id, COALESCE(recipient_name, ''), created_by_member_id,
	created_at, updated_at
	FROM gift_ideas`

func scanGiftIdea(row rowScanner) (domain.GiftIdea, error) {
	var (
		idea      domain.GiftIdea
		recipient sql.NullInt64
		createdBy sql.NullInt64
		createdAt string
		updatedAt string
	)
	if err := row.Scan(
		&idea.ID, &idea.Title, &idea.URL, &idea.Notes,
		&recipient, &idea.RecipientName, &createdBy,
		&createdAt, &updatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.GiftIdea{}, ErrNotFound
		}
		return domain.GiftIdea{}, err
	}
	if recipient.Valid {
		id := recipient.Int64
		idea.RecipientMemberID = &id
	}
	if createdBy.Valid {
		idea.CreatedByMemberID = createdBy.Int64
	}
	idea.CreatedAt = parseTime(createdAt)
	idea.UpdatedAt = parseTime(updatedAt)
	return idea, nil
}

// ListGiftIdeas returns the ideas visible to viewerID, newest first. An idea is
// hidden from the member it is intended for.
func (s *Store) ListGiftIdeas(ctx context.Context, viewerID int64) ([]domain.GiftIdea, error) {
	query := selectGiftIdea
	args := make([]any, 0, 1)
	if viewerID > 0 {
		query += ` WHERE recipient_member_id IS NULL OR recipient_member_id <> ?`
		args = append(args, viewerID)
	}
	query += ` ORDER BY created_at DESC, id DESC`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	ideas := make([]domain.GiftIdea, 0)
	for rows.Next() {
		idea, err := scanGiftIdea(rows)
		if err != nil {
			return nil, err
		}
		ideas = append(ideas, idea)
	}
	return ideas, rows.Err()
}

// GetGiftIdea returns an idea by id, without applying the visibility filter.
func (s *Store) GetGiftIdea(ctx context.Context, id int64) (domain.GiftIdea, error) {
	return scanGiftIdea(s.db.QueryRowContext(ctx, selectGiftIdea+` WHERE id = ?`, id))
}

// CreateGiftIdea inserts an idea and returns the persisted row.
func (s *Store) CreateGiftIdea(ctx context.Context, idea domain.GiftIdea) (domain.GiftIdea, error) {
	created := now()
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO gift_ideas (title, url, notes, recipient_member_id, recipient_name, created_by_member_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		idea.Title,
		nullIfEmpty(idea.URL),
		nullIfEmpty(idea.Notes),
		nullInt64Ptr(idea.RecipientMemberID),
		nullIfEmpty(idea.RecipientName),
		nullInt64Value(idea.CreatedByMemberID),
		formatTime(created),
		formatTime(created),
	)
	if err != nil {
		return domain.GiftIdea{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.GiftIdea{}, err
	}
	return s.GetGiftIdea(ctx, id)
}

// UpdateGiftIdea replaces every editable field of an idea.
func (s *Store) UpdateGiftIdea(ctx context.Context, id int64, idea domain.GiftIdea) (domain.GiftIdea, error) {
	res, err := s.db.ExecContext(ctx, `
		UPDATE gift_ideas
		SET title = ?, url = ?, notes = ?, recipient_member_id = ?, recipient_name = ?, updated_at = ?
		WHERE id = ?`,
		idea.Title,
		nullIfEmpty(idea.URL),
		nullIfEmpty(idea.Notes),
		nullInt64Ptr(idea.RecipientMemberID),
		nullIfEmpty(idea.RecipientName),
		formatTime(now()),
		id,
	)
	if err != nil {
		return domain.GiftIdea{}, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return domain.GiftIdea{}, err
	}
	if affected == 0 {
		return domain.GiftIdea{}, ErrNotFound
	}
	return s.GetGiftIdea(ctx, id)
}

// DeleteGiftIdea removes an idea.
func (s *Store) DeleteGiftIdea(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM gift_ideas WHERE id = ?`, id)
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

func nullInt64Value(v int64) any {
	if v <= 0 {
		return nil
	}
	return v
}
