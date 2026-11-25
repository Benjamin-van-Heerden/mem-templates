package auth

import (
	"context"
	"slices"
)

// User is the signed-in account, as handlers and templates see it.
type User struct {
	ID          string
	Email       string
	Name        string
	Roles       []Role
	Permissions []Permission
	SessionID   string
}

// Has reports whether the user has permission p.
func (u *User) Has(p Permission) bool { return u != nil && slices.Contains(u.Permissions, p) }

// HasRole is for display only (badges, labels). Authorise with Has, never with a role name.
func (u *User) HasRole(r Role) bool { return u != nil && slices.Contains(u.Roles, r) }

type userKey struct{}

// WithUser returns ctx carrying the signed-in user.
func WithUser(ctx context.Context, u *User) context.Context {
	return context.WithValue(ctx, userKey{}, u)
}

// UserFrom returns the signed-in user, or nil on public pages.
func UserFrom(ctx context.Context) *User {
	u, _ := ctx.Value(userKey{}).(*User)
	return u
}

// Can reports whether the signed-in user has permission p. Use it in templates to show or hide actions; the route
// itself still checks with RequirePermission.
func Can(ctx context.Context, p Permission) bool { return UserFrom(ctx).Has(p) }
