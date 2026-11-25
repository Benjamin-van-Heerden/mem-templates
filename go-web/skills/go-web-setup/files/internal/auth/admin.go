package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/jackc/pgx/v5"

	"app/internal/db"
)

// NewAccount is what an admin enters to create an account.
type NewAccount struct {
	Name  string
	Email string
	Roles []Role
}

// CreateUser creates an account with a temporary password, returned so the admin can hand it on. The person must
// replace it at their first sign-in.
func (s *Service) CreateUser(ctx context.Context, actor *User, in NewAccount) (string, error) {
	if !actor.Has(UsersManage) {
		return "", ErrForbidden
	}
	in.Email = normaliseEmail(in.Email)
	if err := validateProfile(in.Name, in.Email); err != nil {
		return "", err
	}
	if err := checkAssignable(in.Roles); err != nil {
		return "", err
	}
	temporary := NewTemporaryPassword()
	hash, err := HashPassword(temporary)
	if err != nil {
		return "", err
	}
	err = db.InTx(ctx, s.pool, func(q *db.Queries) error {
		u, err := q.CreateUser(ctx, db.CreateUserParams{ID: NewID(), Email: in.Email, Name: in.Name, PasswordHash: &hash, MustChangePassword: true, TemporaryPassword: &temporary})
		if isUniqueViolation(err) {
			return ErrEmailTaken
		}
		if err != nil {
			return err
		}
		return addRoles(ctx, q, u.ID, in.Roles)
	})
	return temporary, err
}

// ResetPassword gives an account a new temporary password and signs it out everywhere.
func (s *Service) ResetPassword(ctx context.Context, actor *User, userID string) (string, error) {
	if err := s.guard(ctx, actor, userID); err != nil {
		return "", err
	}
	temporary := NewTemporaryPassword()
	err := db.InTx(ctx, s.pool, func(q *db.Queries) error {
		if err := setPassword(ctx, q, userID, temporary, true); err != nil {
			return err
		}
		return q.DeleteUserSessions(ctx, userID)
	})
	return temporary, err
}

// SetRoles replaces an account's roles. Changing your own roles is refused, so an admin cannot lock themselves out.
func (s *Service) SetRoles(ctx context.Context, actor *User, userID string, roles []Role) error {
	if err := s.guard(ctx, actor, userID); err != nil {
		return err
	}
	if userID == actor.ID {
		return ErrSelf
	}
	if err := checkAssignable(roles); err != nil {
		return err
	}
	return db.InTx(ctx, s.pool, func(q *db.Queries) error {
		if err := q.DeleteUserRoles(ctx, userID); err != nil {
			return err
		}
		return addRoles(ctx, q, userID, roles)
	})
}

// DeleteUser deletes an account with its sessions and everything that references it.
func (s *Service) DeleteUser(ctx context.Context, actor *User, userID string) error {
	if err := s.guard(ctx, actor, userID); err != nil {
		return err
	}
	if userID == actor.ID {
		return ErrSelf
	}
	return s.q.DeleteUser(ctx, userID)
}

// guard refuses changes by someone without UsersManage, and any change to the super admin.
func (s *Service) guard(ctx context.Context, actor *User, userID string) error {
	if !actor.Has(UsersManage) {
		return ErrForbidden
	}
	roles, err := s.q.ListUserRoles(ctx, userID)
	if err != nil {
		return err
	}
	if slices.Contains(roles, string(SuperAdmin)) {
		return ErrProtected
	}
	if _, err := s.q.GetUser(ctx, userID); errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("user %s: %w", userID, err)
	} else if err != nil {
		return err
	}
	return nil
}

func checkAssignable(roles []Role) error {
	for _, r := range roles {
		if !Assignable(r) {
			return ErrUnknownRole
		}
	}
	return nil
}

func addRoles(ctx context.Context, q *db.Queries, userID string, roles []Role) error {
	for _, r := range roleStrings(roles) {
		if err := q.AddUserRole(ctx, db.AddUserRoleParams{UserID: userID, Role: r}); err != nil {
			return err
		}
	}
	return nil
}

// SuperAdminAccount is the account the SUPER_ADMIN_* variables describe.
type SuperAdminAccount struct {
	Email    string
	Name     string
	Password string
}

// SyncSuperAdmin makes the database match the SUPER_ADMIN_* variables at every start: the account exists with that
// name and password, holds the super_admin role, and is the only account that does. Changing the variable and
// restarting rotates the password.
func (s *Service) SyncSuperAdmin(ctx context.Context, want SuperAdminAccount, log *slog.Logger) error {
	email := normaliseEmail(want.Email)
	return db.InTx(ctx, s.pool, func(q *db.Queries) error {
		u, err := q.GetUserByEmail(ctx, email)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			hash, err := HashPassword(want.Password)
			if err != nil {
				return err
			}
			u, err = q.CreateUser(ctx, db.CreateUserParams{ID: NewID(), Email: email, Name: want.Name, PasswordHash: &hash})
			if err != nil {
				return err
			}
			log.Info("created the super admin", "email", email)
		case err != nil:
			return err
		default:
			if u.Name != want.Name {
				if err := q.UpdateUserProfile(ctx, db.UpdateUserProfileParams{ID: u.ID, Email: email, Name: want.Name}); err != nil {
					return err
				}
			}
			if ok, rehash, _ := verifyStored(want.Password, u.PasswordHash); !ok || rehash || u.MustChangePassword {
				if err := setPassword(ctx, q, u.ID, want.Password, false); err != nil {
					return err
				}
				log.Info("updated the super admin's password", "email", email)
			}
		}
		holders, err := q.ListUserIDsWithRole(ctx, string(SuperAdmin))
		if err != nil {
			return err
		}
		for _, id := range holders {
			if id != u.ID {
				if err := q.RemoveUserRole(ctx, db.RemoveUserRoleParams{UserID: id, Role: string(SuperAdmin)}); err != nil {
					return err
				}
				log.Warn("removed super_admin from another account", "user", id)
			}
		}
		return q.AddUserRole(ctx, db.AddUserRoleParams{UserID: u.ID, Role: string(SuperAdmin)})
	})
}

func verifyStored(password string, hash *string) (ok, rehash bool, err error) {
	if hash == nil {
		return false, false, nil
	}
	return VerifyPassword(password, *hash)
}
