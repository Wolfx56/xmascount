package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Session is a server-side browser session (BFF pattern).
type Session struct {
	IDHash    string
	MemberID  int64
	Subject   string
	Username  string
	Name      string
	Email     string
	CreatedAt time.Time
	ExpiresAt time.Time
}

// CreateSession stores a session.
func (s *Store) CreateSession(ctx context.Context, sess Session) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO sessions (id_hash, member_id, subject, username, name, email, created_at, expires_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		sess.IDHash, sess.MemberID, sess.Subject, sess.Username, sess.Name, sess.Email,
		formatTime(sess.CreatedAt), formatTime(sess.ExpiresAt))
	return err
}

// ValidSession returns the session if it exists and has not expired.
func (s *Store) ValidSession(ctx context.Context, idHash string, at time.Time) (Session, error) {
	if idHash == "" {
		return Session{}, ErrNotFound
	}
	var (
		sess    Session
		created string
		expires string
		name    sql.NullString
		email   sql.NullString
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT id_hash, member_id, subject, username, name, email, created_at, expires_at
		FROM sessions
		WHERE id_hash = ? AND expires_at > ?`,
		idHash, formatTime(at)).Scan(
		&sess.IDHash, &sess.MemberID, &sess.Subject, &sess.Username, &name, &email, &created, &expires)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Session{}, ErrNotFound
		}
		return Session{}, err
	}
	sess.Name = name.String
	sess.Email = email.String
	sess.CreatedAt = parseTime(created)
	sess.ExpiresAt = parseTime(expires)
	return sess, nil
}

// DeleteSession removes a session.
func (s *Store) DeleteSession(ctx context.Context, idHash string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE id_hash = ?`, idHash)
	return err
}
