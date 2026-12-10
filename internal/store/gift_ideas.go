package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"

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
	idea.RecipientMemberIDs = make([]int64, 0)
	idea.CreatedAt = parseTime(createdAt)
	idea.UpdatedAt = parseTime(updatedAt)
	return idea, nil
}

// ListGiftIdeas returns the ideas visible to viewerID, newest first. An idea is
// hidden from every member it is intended for.
func (s *Store) ListGiftIdeas(ctx context.Context, viewerID int64) ([]domain.GiftIdea, error) {
	query := selectGiftIdea
	args := make([]any, 0, 1)
	if viewerID > 0 {
		query += ` WHERE NOT EXISTS (
			SELECT 1 FROM gift_idea_recipients r
			WHERE r.idea_id = gift_ideas.id AND r.member_id = ?
		)`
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
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	for i := range ideas {
		if err := s.loadGiftIdeaRecipients(ctx, &ideas[i]); err != nil {
			return nil, err
		}
	}
	return ideas, nil
}

// GetGiftIdea returns an idea by id, without applying the visibility filter.
func (s *Store) GetGiftIdea(ctx context.Context, id int64) (domain.GiftIdea, error) {
	idea, err := scanGiftIdea(s.db.QueryRowContext(ctx, selectGiftIdea+` WHERE id = ?`, id))
	if err != nil {
		return domain.GiftIdea{}, err
	}
	if err := s.loadGiftIdeaRecipients(ctx, &idea); err != nil {
		return domain.GiftIdea{}, err
	}
	return idea, nil
}

// CreateGiftIdea inserts an idea and its recipients in a single transaction.
func (s *Store) CreateGiftIdea(ctx context.Context, idea domain.GiftIdea) (domain.GiftIdea, error) {
	idea, err := normalizeGiftIdeaRecipients(idea)
	if err != nil {
		return domain.GiftIdea{}, err
	}
	if err := domain.ValidateGiftIdea(idea); err != nil {
		return domain.GiftIdea{}, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.GiftIdea{}, err
	}
	defer func() { _ = tx.Rollback() }()

	timestamp := formatTime(now())
	res, err := tx.ExecContext(ctx, `
		INSERT INTO gift_ideas (title, url, notes, recipient_member_id, recipient_name, created_by_member_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		idea.Title,
		nullIfEmpty(idea.URL),
		nullIfEmpty(idea.Notes),
		nullInt64Ptr(idea.RecipientMemberID),
		nullIfEmpty(idea.RecipientName),
		nullInt64Value(idea.CreatedByMemberID),
		timestamp,
		timestamp,
	)
	if err != nil {
		return domain.GiftIdea{}, fmt.Errorf("insert gift idea: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.GiftIdea{}, err
	}
	if err := insertGiftIdeaRecipients(ctx, tx, id, idea.RecipientMemberIDs); err != nil {
		return domain.GiftIdea{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.GiftIdea{}, err
	}
	return s.GetGiftIdea(ctx, id)
}

// UpdateGiftIdea replaces every editable field and the recipient list.
func (s *Store) UpdateGiftIdea(ctx context.Context, id int64, idea domain.GiftIdea) (domain.GiftIdea, error) {
	idea, err := normalizeGiftIdeaRecipients(idea)
	if err != nil {
		return domain.GiftIdea{}, err
	}
	if err := domain.ValidateGiftIdea(idea); err != nil {
		return domain.GiftIdea{}, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.GiftIdea{}, err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `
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
		return domain.GiftIdea{}, fmt.Errorf("update gift idea: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return domain.GiftIdea{}, err
	}
	if affected == 0 {
		return domain.GiftIdea{}, ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM gift_idea_recipients WHERE idea_id = ?`, id); err != nil {
		return domain.GiftIdea{}, err
	}
	if err := insertGiftIdeaRecipients(ctx, tx, id, idea.RecipientMemberIDs); err != nil {
		return domain.GiftIdea{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.GiftIdea{}, err
	}
	return s.GetGiftIdea(ctx, id)
}

// DeleteGiftIdea removes an idea; its recipient rows cascade.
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

func (s *Store) loadGiftIdeaRecipients(ctx context.Context, idea *domain.GiftIdea) error {
	ids, err := s.listGiftIdeaRecipientIDs(ctx, idea.ID)
	if err != nil {
		return err
	}
	idea.RecipientMemberIDs = ids
	if len(ids) > 0 {
		id := ids[0]
		idea.RecipientMemberID = &id
	} else {
		idea.RecipientMemberID = nil
	}
	return nil
}

func (s *Store) listGiftIdeaRecipientIDs(ctx context.Context, ideaID int64) ([]int64, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT member_id FROM gift_idea_recipients WHERE idea_id = ? ORDER BY member_id`, ideaID)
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

func insertGiftIdeaRecipients(ctx context.Context, tx *sql.Tx, ideaID int64, memberIDs []int64) error {
	for _, memberID := range memberIDs {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO gift_idea_recipients (idea_id, member_id) VALUES (?, ?)`,
			ideaID, memberID); err != nil {
			return fmt.Errorf("insert gift idea recipient: %w", err)
		}
	}
	return nil
}

// normalizeGiftIdeaRecipients turns the legacy single recipient into a list,
// sorts and validates the identifiers, and keeps the legacy field in sync.
func normalizeGiftIdeaRecipients(idea domain.GiftIdea) (domain.GiftIdea, error) {
	ids := append([]int64(nil), idea.RecipientMemberIDs...)
	if idea.RecipientMemberIDs == nil && idea.RecipientMemberID != nil && *idea.RecipientMemberID > 0 {
		ids = []int64{*idea.RecipientMemberID}
	}
	seen := make(map[int64]bool, len(ids))
	for _, id := range ids {
		if id <= 0 || seen[id] {
			return domain.GiftIdea{}, fmt.Errorf("les destinataires doivent être des membres distincts")
		}
		seen[id] = true
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	idea.RecipientMemberIDs = ids
	if len(ids) > 0 {
		first := ids[0]
		idea.RecipientMemberID = &first
	} else {
		idea.RecipientMemberID = nil
	}
	return idea, nil
}

func nullInt64Value(v int64) any {
	if v <= 0 {
		return nil
	}
	return v
}
