package auth

import "slices"

// Permission is something a user may do. Code checks permissions, never role names: RequirePermission on routes,
// Can in handlers and templates.
type Permission string

const (
	// AppUse lets a person into the signed-in app at all.
	AppUse Permission = "app:use"
	// UsersManage is user management: creating accounts, resetting passwords, assigning roles.
	UsersManage Permission = "users:manage"
)

// Role is a named set of permissions. A user holds any number of roles (the user_roles table) and has the union of
// their permissions, plus Everyone's.
type Role string

const (
	// SuperAdmin is held by exactly one account, the one from the SUPER_ADMIN_* variables. It is never assigned
	// through the app (Assignable).
	SuperAdmin Role = "super_admin"
	Admin      Role = "admin"
)

// Everyone lists the permissions every signed-in account has, with or without roles.
var Everyone = []Permission{AppUse}

// Roles maps each role to its permissions. To add a user type: add a Role constant, an entry here, and a label in
// RoleLabels; to add a capability: a Permission constant, granted to the roles that need it. No migration is needed.
var Roles = map[Role][]Permission{
	SuperAdmin: {UsersManage},
	Admin:      {UsersManage},
}

// RoleLabels are the names the app shows, in the order it lists them.
var RoleLabels = []struct {
	Role  Role
	Label string
}{
	{SuperAdmin, "Super admin"},
	{Admin, "Admin"},
}

// Assignable reports whether admins may give a role through the app.
func Assignable(r Role) bool {
	_, known := Roles[r]
	return known && r != SuperAdmin
}

// PermissionsOf returns the permissions granted by roles, plus Everyone's.
func PermissionsOf(roles []Role) []Permission {
	perms := slices.Clone(Everyone)
	for _, r := range roles {
		perms = append(perms, Roles[r]...)
	}
	slices.Sort(perms)
	return slices.Compact(perms)
}
