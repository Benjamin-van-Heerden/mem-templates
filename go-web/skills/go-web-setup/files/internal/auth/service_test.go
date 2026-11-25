package auth

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"app/internal/db"
	"app/internal/dbtest"
)

var attempt = Attempt{IP: "192.0.2.1", UserAgent: "test"}

func newService(t *testing.T) (*Service, *db.Queries) {
	t.Helper()
	pool := dbtest.New(t)
	return NewService(pool, true), db.New(pool)
}

func superAdmin(t *testing.T, s *Service) *User {
	t.Helper()
	ctx := context.Background()
	if err := s.SyncSuperAdmin(ctx, SuperAdminAccount{Email: "root@example.com", Name: "Root", Password: "root-password-1"}, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatal(err)
	}
	token, err := s.SignIn(ctx, "root@example.com", "root-password-1", attempt)
	if err != nil {
		t.Fatal(err)
	}
	u, _, err := s.Session(ctx, token)
	if err != nil || u == nil {
		t.Fatalf("session: %v %v", u, err)
	}
	return u
}

func TestTemporaryPasswordOpensNoSession(t *testing.T) {
	t.Parallel()
	s, _ := newService(t)
	ctx := context.Background()
	root := superAdmin(t, s)

	temporary, err := s.CreateUser(ctx, root, NewAccount{Name: "Ann", Email: "Ann@Example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SignIn(ctx, "ann@example.com", temporary, attempt); !errors.Is(err, ErrPasswordChangeRequired) {
		t.Fatalf("sign-in with a temporary password: %v", err)
	}
	if _, err := s.ChangeTemporaryPassword(ctx, "ann@example.com", temporary, "short", attempt); !errors.Is(err, ErrWeakPassword) {
		t.Fatalf("weak password: %v", err)
	}
	token, err := s.ChangeTemporaryPassword(ctx, "ann@example.com", temporary, "anns-own-password", attempt)
	if err != nil {
		t.Fatal(err)
	}
	u, _, err := s.Session(ctx, token)
	if err != nil || u == nil || u.Has(UsersManage) || !u.Has(AppUse) {
		t.Fatalf("Ann's session: %+v %v", u, err)
	}
	if _, err := s.SignIn(ctx, "ann@example.com", temporary, attempt); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("the temporary password still works: %v", err)
	}
}

func TestResetPasswordEndsSessions(t *testing.T) {
	t.Parallel()
	s, _ := newService(t)
	ctx := context.Background()
	root := superAdmin(t, s)
	temporary, _ := s.CreateUser(ctx, root, NewAccount{Name: "Ben", Email: "ben@example.com", Roles: []Role{Admin}})
	token, err := s.ChangeTemporaryPassword(ctx, "ben@example.com", temporary, "bens-own-password", attempt)
	if err != nil {
		t.Fatal(err)
	}
	ben, _, _ := s.Session(ctx, token)
	if _, err := s.ResetPassword(ctx, root, ben.ID); err != nil {
		t.Fatal(err)
	}
	if u, _, _ := s.Session(ctx, token); u != nil {
		t.Error("the session survived a password reset")
	}
	if _, err := s.SignIn(ctx, "ben@example.com", "bens-own-password", attempt); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("the old password still works: %v", err)
	}
}

func TestSuperAdminIsProtected(t *testing.T) {
	t.Parallel()
	s, _ := newService(t)
	ctx := context.Background()
	root := superAdmin(t, s)
	temporary, _ := s.CreateUser(ctx, root, NewAccount{Name: "Cat", Email: "cat@example.com", Roles: []Role{Admin}})
	token, _ := s.ChangeTemporaryPassword(ctx, "cat@example.com", temporary, "cats-own-password", attempt)
	cat, _, _ := s.Session(ctx, token)

	if _, err := s.ResetPassword(ctx, cat, root.ID); !errors.Is(err, ErrProtected) {
		t.Errorf("reset the super admin: %v", err)
	}
	if err := s.DeleteUser(ctx, cat, root.ID); !errors.Is(err, ErrProtected) {
		t.Errorf("delete the super admin: %v", err)
	}
	if _, err := s.CreateUser(ctx, cat, NewAccount{Name: "Dee", Email: "dee@example.com", Roles: []Role{SuperAdmin}}); !errors.Is(err, ErrUnknownRole) {
		t.Errorf("assign super_admin: %v", err)
	}
	if err := s.SetRoles(ctx, cat, cat.ID, nil); !errors.Is(err, ErrSelf) {
		t.Errorf("change own roles: %v", err)
	}
}

func TestSyncSuperAdminRotatesPassword(t *testing.T) {
	t.Parallel()
	s, _ := newService(t)
	ctx := context.Background()
	superAdmin(t, s)
	log := slog.New(slog.DiscardHandler)
	if err := s.SyncSuperAdmin(ctx, SuperAdminAccount{Email: "root@example.com", Name: "Root", Password: "rotated-password"}, log); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SignIn(ctx, "root@example.com", "root-password-1", attempt); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("old password: %v", err)
	}
	if _, err := s.SignIn(ctx, "root@example.com", "rotated-password", attempt); err != nil {
		t.Errorf("new password: %v", err)
	}
}

func TestImportedBetterAuthHashIsUpgraded(t *testing.T) {
	t.Parallel()
	s, q := newService(t)
	ctx := context.Background()
	hash := betterAuthHash
	if _, err := q.CreateUser(ctx, db.CreateUserParams{ID: "imported-id", Email: "old@example.com", Name: "Old", PasswordHash: &hash}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SignIn(ctx, "old@example.com", "better-auth-password", attempt); err != nil {
		t.Fatal(err)
	}
	u, err := q.GetUser(ctx, "imported-id")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(*u.PasswordHash, "$argon2id$") {
		t.Errorf("hash not upgraded: %s", *u.PasswordHash)
	}
}

func TestSessionTokenIsStoredHashed(t *testing.T) {
	t.Parallel()
	s, _ := newService(t)
	ctx := context.Background()
	root := superAdmin(t, s)
	var stored string
	if err := s.pool.QueryRow(ctx, "SELECT id FROM sessions WHERE user_id = $1 LIMIT 1", root.ID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if u, _, _ := s.Session(ctx, stored); u != nil {
		t.Error("the stored session id works as a token")
	}
}

func TestSignInIsRateLimited(t *testing.T) {
	t.Parallel()
	s, _ := newService(t)
	ctx := context.Background()
	var err error
	for range 6 {
		_, err = s.SignIn(ctx, "nobody@example.com", "wrong-password", attempt)
	}
	if !errors.Is(err, ErrRateLimited) {
		t.Errorf("sixth attempt: %v", err)
	}
}
