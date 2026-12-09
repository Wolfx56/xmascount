package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/Wolfx56/xmascount/internal/domain"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	st, err := Open(filepath.Join(t.TempDir(), "xmascount.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestMembersCRUD(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	created, err := st.CreateMember(ctx, domain.Member{
		Name: "Alice", Email: "Alice@Example.com", Color: "#9E1B32", Role: domain.RoleAdmin, Active: true,
	})
	if err != nil {
		t.Fatalf("CreateMember: %v", err)
	}
	if created.ID == 0 || !created.Active || created.Role != domain.RoleAdmin {
		t.Fatalf("unexpected member: %+v", created)
	}

	byEmail, err := st.GetMemberByEmail(ctx, "alice@example.com")
	if err != nil || byEmail.ID != created.ID {
		t.Fatalf("GetMemberByEmail = %+v, %v", byEmail, err)
	}

	if _, err := st.CreateMember(ctx, domain.Member{Name: "Duplicate", Email: "alice@example.com", Active: true}); !errors.Is(err, ErrEmailExists) {
		t.Fatalf("duplicate email error = %v, want ErrEmailExists", err)
	}

	name := "Alice Martin"
	updated, err := st.UpdateMember(ctx, created.ID, MemberUpdate{Name: &name})
	if err != nil || updated.Name != name {
		t.Fatalf("UpdateMember = %+v, %v", updated, err)
	}

	active := false
	archived, err := st.UpdateMember(ctx, created.ID, MemberUpdate{Active: &active})
	if err != nil || archived.Active {
		t.Fatalf("archive = %+v, %v", archived, err)
	}

	activeMembers, err := st.ListMembers(ctx, false)
	if err != nil || len(activeMembers) != 0 {
		t.Fatalf("ListMembers(active only) = %+v, %v", activeMembers, err)
	}
	allMembers, err := st.ListMembers(ctx, true)
	if err != nil || len(allMembers) != 1 {
		t.Fatalf("ListMembers(all) = %+v, %v", allMembers, err)
	}
}

func TestCountActiveAdmins(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	if _, err := st.CreateMember(ctx, domain.Member{Name: "Admin", Role: domain.RoleAdmin, Active: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateMember(ctx, domain.Member{Name: "Member", Role: domain.RoleMember, Active: true}); err != nil {
		t.Fatal(err)
	}
	count, err := st.CountActiveAdmins(ctx)
	if err != nil || count != 1 {
		t.Fatalf("CountActiveAdmins = %d, %v", count, err)
	}
}

func TestSessions(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	member, err := st.CreateMember(ctx, domain.Member{Name: "Alice", Role: domain.RoleAdmin, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	sess := Session{
		IDHash: "hash", MemberID: member.ID, Subject: "sub", Username: "alice",
		Name: "Alice", Email: "alice@example.com",
		CreatedAt: now, ExpiresAt: now.Add(time.Hour),
	}
	if err := st.CreateSession(ctx, sess); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	got, err := st.ValidSession(ctx, "hash", now.Add(time.Minute))
	if err != nil || got.MemberID != member.ID {
		t.Fatalf("ValidSession = %+v, %v", got, err)
	}
	if _, err := st.ValidSession(ctx, "hash", now.Add(2*time.Hour)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired session error = %v, want ErrNotFound", err)
	}
	if err := st.DeleteSession(ctx, "hash"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.ValidSession(ctx, "hash", now); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted session error = %v, want ErrNotFound", err)
	}
}

func TestUpsertLoginMember(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	first, err := st.UpsertLoginMember(ctx, LoginIdentity{
		Subject: "sub-alice", Username: "alice", Name: "Alice", Email: "alice@example.com",
	})
	if err != nil {
		t.Fatalf("first login: %v", err)
	}
	if first.Role != domain.RoleAdmin || !first.KeycloakLinked {
		t.Fatalf("first member should be a linked admin: %+v", first)
	}

	second, err := st.UpsertLoginMember(ctx, LoginIdentity{
		Subject: "sub-bob", Username: "bob", Name: "Bob", Email: "bob@example.com",
	})
	if err != nil {
		t.Fatalf("second login: %v", err)
	}
	if second.Role != domain.RoleMember || second.ID == first.ID {
		t.Fatalf("second member should be a regular member: %+v", second)
	}

	// An invited member is linked by email and promoted by the Keycloak admin role.
	invited, err := st.CreateMember(ctx, domain.Member{
		Name: "Chloé", Email: "chloe@example.com", Role: domain.RoleMember, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	linked, err := st.UpsertLoginMember(ctx, LoginIdentity{
		Subject: "sub-chloe", Username: "chloe", Name: "Chloé", Email: "CHLOE@example.com", Admin: true,
	})
	if err != nil {
		t.Fatalf("invited login: %v", err)
	}
	if linked.ID != invited.ID || linked.Role != domain.RoleAdmin || !linked.KeycloakLinked {
		t.Fatalf("invited member not linked/promoted: %+v", linked)
	}
}

func TestUpsertLoginMemberInactive(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	created, err := st.CreateMember(ctx, domain.Member{Name: "Old", Email: "old@example.com", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	active := false
	if _, err := st.UpdateMember(ctx, created.ID, MemberUpdate{Active: &active}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.UpsertLoginMember(ctx, LoginIdentity{Subject: "sub-old", Email: "old@example.com"}); !errors.Is(err, ErrInactive) {
		t.Fatalf("error = %v, want ErrInactive", err)
	}
}
