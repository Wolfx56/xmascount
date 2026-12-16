package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/Wolfx56/xmascount/internal/domain"
)

const selectMember = `SELECT id, COALESCE(keycloak_sub, ''), COALESCE(email, ''), name, color, role, active, created_at FROM members`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanMember(row rowScanner) (domain.Member, error) {
	var (
		m       domain.Member
		active  int
		created string
	)
	if err := row.Scan(&m.ID, &m.KeycloakSub, &m.Email, &m.Name, &m.Color, &m.Role, &active, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Member{}, ErrNotFound
		}
		return domain.Member{}, err
	}
	m.Active = active == 1
	m.CreatedAt = parseTime(created)
	m.KeycloakLinked = m.KeycloakSub != ""
	return m, nil
}

// ListMembers returns the members. Inactive members are included only when
// includeInactive is true.
func (s *Store) ListMembers(ctx context.Context, includeInactive bool) ([]domain.Member, error) {
	query := selectMember
	if !includeInactive {
		query += ` WHERE active = 1`
	}
	query += ` ORDER BY active DESC, name COLLATE NOCASE, id`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	members := make([]domain.Member, 0)
	for rows.Next() {
		m, err := scanMember(rows)
		if err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

// GetMember returns a member by id.
func (s *Store) GetMember(ctx context.Context, id int64) (domain.Member, error) {
	return scanMember(s.db.QueryRowContext(ctx, selectMember+` WHERE id = ?`, id))
}

// GetMemberBySubject returns a member by Keycloak subject.
func (s *Store) GetMemberBySubject(ctx context.Context, subject string) (domain.Member, error) {
	if strings.TrimSpace(subject) == "" {
		return domain.Member{}, ErrNotFound
	}
	return scanMember(s.db.QueryRowContext(ctx, selectMember+` WHERE keycloak_sub = ?`, subject))
}

// GetMemberByEmail returns a member by email (case-insensitive).
func (s *Store) GetMemberByEmail(ctx context.Context, email string) (domain.Member, error) {
	if strings.TrimSpace(email) == "" {
		return domain.Member{}, ErrNotFound
	}
	return scanMember(s.db.QueryRowContext(ctx, selectMember+` WHERE lower(email) = lower(?)`, email))
}

// CreateMember inserts a member and returns the persisted row.
func (s *Store) CreateMember(ctx context.Context, m domain.Member) (domain.Member, error) {
	if strings.TrimSpace(m.Name) == "" {
		return domain.Member{}, errors.New("member name must not be empty")
	}
	if m.Color == "" {
		m.Color = domain.ColorForIndex(0)
	}
	if m.Role == "" {
		m.Role = domain.RoleMember
	}
	created := now()
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO members (keycloak_sub, email, name, color, role, active, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		nullIfEmpty(m.KeycloakSub), nullIfEmpty(m.Email), strings.TrimSpace(m.Name), m.Color, m.Role, boolInt(m.Active), formatTime(created))
	if err != nil {
		if isUniqueError(err) {
			return domain.Member{}, ErrEmailExists
		}
		return domain.Member{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.Member{}, err
	}
	return s.GetMember(ctx, id)
}

// MemberUpdate holds optional member fields. Nil fields are left untouched.
type MemberUpdate struct {
	Name   *string
	Email  *string
	Color  *string
	Role   *string
	Active *bool
}

// UpdateMember updates the provided fields and returns the fresh member.
func (s *Store) UpdateMember(ctx context.Context, id int64, upd MemberUpdate) (domain.Member, error) {
	sets := make([]string, 0, 5)
	args := make([]any, 0, 6)

	if upd.Name != nil {
		sets = append(sets, "name = ?")
		args = append(args, strings.TrimSpace(*upd.Name))
	}
	if upd.Email != nil {
		sets = append(sets, "email = ?")
		args = append(args, nullIfEmpty(*upd.Email))
	}
	if upd.Color != nil {
		sets = append(sets, "color = ?")
		args = append(args, *upd.Color)
	}
	if upd.Role != nil {
		sets = append(sets, "role = ?")
		args = append(args, *upd.Role)
	}
	if upd.Active != nil {
		sets = append(sets, "active = ?")
		args = append(args, boolInt(*upd.Active))
	}
	if len(sets) == 0 {
		return s.GetMember(ctx, id)
	}

	args = append(args, id)
	res, err := s.db.ExecContext(ctx, `UPDATE members SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...) // #nosec G202 -- only fixed column assignments are joined; values are placeholders.
	if err != nil {
		if isUniqueError(err) {
			return domain.Member{}, ErrEmailExists
		}
		return domain.Member{}, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return domain.Member{}, err
	}
	if affected == 0 {
		return domain.Member{}, ErrNotFound
	}
	return s.GetMember(ctx, id)
}

// CountActiveAdmins returns the number of active administrators.
func (s *Store) CountActiveAdmins(ctx context.Context) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM members WHERE role = 'admin' AND active = 1`).Scan(&count)
	return count, err
}

// EnsureDevMember creates (or repairs) the member used when authentication is
// disabled for local development.
func (s *Store) EnsureDevMember(ctx context.Context) (domain.Member, error) {
	m, err := s.GetMemberBySubject(ctx, "dev-mode")
	if err == nil {
		if m.Active && m.Role == domain.RoleAdmin {
			return m, nil
		}
		active, role := true, domain.RoleAdmin
		return s.UpdateMember(ctx, m.ID, MemberUpdate{Active: &active, Role: &role})
	}
	if !errors.Is(err, ErrNotFound) {
		return domain.Member{}, err
	}
	return s.CreateMember(ctx, domain.Member{
		KeycloakSub: "dev-mode",
		Name:        "Dev",
		Color:       domain.ColorForIndex(0),
		Role:        domain.RoleAdmin,
		Active:      true,
	})
}

// LoginIdentity is the normalized identity extracted from the OIDC ID token.
type LoginIdentity struct {
	Subject  string
	Username string
	Name     string
	Email    string
	Admin    bool
}

// UpsertLoginMember links an OIDC identity to a family member, creating the
// member on first login. The first member ever created becomes admin. A
// Keycloak admin role promotes an existing member but never demotes one, so a
// misconfigured realm cannot lock the family out.
func (s *Store) UpsertLoginMember(ctx context.Context, identity LoginIdentity) (domain.Member, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Member{}, err
	}
	defer func() { _ = tx.Rollback() }()

	subject := strings.TrimSpace(identity.Subject)
	if subject == "" {
		return domain.Member{}, errors.New("identity without subject")
	}
	display := strings.TrimSpace(identity.Name)
	if display == "" {
		display = strings.TrimSpace(identity.Username)
	}
	if display == "" {
		display = strings.TrimSpace(identity.Email)
	}
	if display == "" {
		display = subject
	}
	email := strings.TrimSpace(identity.Email)

	// 1. Already linked by Keycloak subject.
	member, err := scanMember(tx.QueryRowContext(ctx, selectMember+` WHERE keycloak_sub = ?`, subject))
	switch {
	case err == nil:
		if !member.Active {
			return domain.Member{}, ErrInactive
		}
		role := member.Role
		if identity.Admin {
			role = domain.RoleAdmin
		}
		if _, err := tx.ExecContext(ctx, `UPDATE members SET name = ?, email = ?, role = ? WHERE id = ?`,
			display, nullIfEmpty(email), role, member.ID); err != nil {
			return domain.Member{}, fmt.Errorf("update linked member: %w", err)
		}
		member.Name, member.Email, member.Role = display, email, role
		if err := tx.Commit(); err != nil {
			return domain.Member{}, err
		}
		return member, nil
	case errors.Is(err, ErrNotFound):
		// continue
	default:
		return domain.Member{}, err
	}

	// 2. Existing member invited with the same email.
	if email != "" {
		member, err = scanMember(tx.QueryRowContext(ctx, selectMember+` WHERE lower(email) = lower(?)`, email))
		switch {
		case err == nil:
			if !member.Active {
				return domain.Member{}, ErrInactive
			}
			role := member.Role
			if identity.Admin {
				role = domain.RoleAdmin
			}
			if _, err := tx.ExecContext(ctx, `UPDATE members SET keycloak_sub = ?, name = ?, role = ? WHERE id = ?`,
				subject, display, role, member.ID); err != nil {
				return domain.Member{}, fmt.Errorf("link member by email: %w", err)
			}
			member.KeycloakSub, member.KeycloakLinked = subject, true
			member.Name, member.Role = display, role
			if err := tx.Commit(); err != nil {
				return domain.Member{}, err
			}
			return member, nil
		case errors.Is(err, ErrNotFound):
			// continue
		default:
			return domain.Member{}, err
		}
	}

	// 3. First login: create the member.
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM members`).Scan(&count); err != nil {
		return domain.Member{}, err
	}
	role := domain.RoleMember
	if identity.Admin || count == 0 {
		role = domain.RoleAdmin
	}
	created := now()
	res, err := tx.ExecContext(ctx, `
		INSERT INTO members (keycloak_sub, email, name, color, role, active, created_at)
		VALUES (?, ?, ?, ?, ?, 1, ?)`,
		subject, nullIfEmpty(email), display, domain.ColorForIndex(count), role, formatTime(created))
	if err != nil {
		if isUniqueError(err) {
			return domain.Member{}, ErrEmailExists
		}
		return domain.Member{}, fmt.Errorf("create member on login: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.Member{}, err
	}
	member = domain.Member{
		ID:             id,
		KeycloakSub:    subject,
		Email:          email,
		Name:           display,
		Color:          domain.ColorForIndex(count),
		Role:           role,
		Active:         true,
		CreatedAt:      created,
		KeycloakLinked: true,
	}
	if err := tx.Commit(); err != nil {
		return domain.Member{}, err
	}
	return member, nil
}
