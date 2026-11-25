---
name: auth
description: Authentication and authorisation in this project - the internal/auth module, sessions in a cookie with hashed tokens, Argon2id passwords, temporary passwords and resets, login rate limits, the single super admin, roles and permissions (RBAC) and adding a user type or permission, user management, and importing users with their password hashes from another system such as better-auth. Use when touching sign-in, passwords, sessions, protected routes, roles, permissions or users.
---

# Auth

The app has its own small auth module (`internal/auth`), with its tables in the app's migrations and its queries through sqlc. There is no hosted identity provider and no sign-up: accounts come from the `SUPER_ADMIN_*` variables and from admins on `/admin/users`.

```text
internal/auth/service.go     Service: sign-in, temporary passwords, password change, sessions
internal/auth/admin.go       user management (create, reset, roles, delete) and SyncSuperAdmin
internal/auth/roles.go       permissions, roles and the role → permission map: edit here to add a user type
internal/auth/context.go     User, UserFrom(ctx), Can(ctx, p)
internal/auth/middleware.go  the session cookie, LoadSession, RequirePermission, LoginURL, SafeNext
internal/auth/password.go    Argon2id hashing and verification
internal/auth/legacy.go      verifiers for hashes imported from other systems
internal/auth/tokens.go      ids, session tokens, temporary passwords
internal/auth/ratelimit.go   per-IP and per-account login limits
internal/account/            the login page, choose-a-password step, sign-out, change password
internal/users/              user management UI (/admin/users)
internal/db/migrations/00001_auth.sql, internal/db/queries/{users,sessions}.sql
```

## Sessions

- Signing in creates a random token (`crypto/rand.Text`, 128 bits). The browser gets it in an HttpOnly, SameSite=Lax cookie named `__Host-session` (Secure; on plain `http://localhost`, `session`). The database stores only its SHA-256, so a leaked database or backup holds no usable session.
- A session lasts 7 days without use; each use more than a day after the last refresh extends it (`SessionDuration`, `RefreshAfter`).
- `LoadSession` middleware puts the user in the context. A database error answers 500 rather than signing the person out.
- Signing out deletes the session. A password change ends all other sessions; a reset ends all of them. An hourly job deletes expired sessions.

## Passwords

- New passwords are hashed with **Argon2id** (`m=64 MiB, t=2, p=1`) in the PHC format, and must be at least 12 characters.
- `VerifyPassword` also accepts the **legacy formats** in `legacy.go` and reports `rehash`. `checkPassword` then rehashes with the current Argon2id parameters while it holds the password, so imported or outdated hashes disappear as people sign in. Raising the Argon2 parameters later works the same way.
- An unknown email is checked against a dummy hash, so a missing account takes as long as a wrong password.
- **Rate limits:** 10 attempts at once, then one every 6 seconds per IP address, and 5 at once, then one a minute per account. They are in memory, which is right for one instance. The IP comes from `X-Forwarded-For` only when the request arrives from a proxy on the same machine (Caddy).

## Temporary passwords

Admins never type passwords. Creating an account, and every reset, generates a temporary password (three groups of five unambiguous characters) that `/admin/users` shows with a copy button until it is used.

- Signing in with it opens **no session**: `SignIn` returns `ErrPasswordChangeRequired`, and the login page asks the person to choose their own password. `ChangeTemporaryPassword` checks the temporary password again, sets the new one, clears the flag and opens the session.
- The temporary password is stored in clear (`users.temporary_password`) only until it is replaced, so admins can read it out. Sessions are never valid while `must_change_password` is set.

## The super admin

Exactly one account holds `super_admin`: the one in `SUPER_ADMIN_EMAIL`, `SUPER_ADMIN_NAME` and `SUPER_ADMIN_PASSWORD`. `SyncSuperAdmin` runs at every start: it creates the account, updates its name and password from the variables, and removes the role from anyone else. To rotate the password, change the variable and restart.

No one, the super admin included, can reset, delete, re-role or assign `super_admin` through the app (`ErrProtected`, `Assignable`). Nobody can change their own roles or delete themselves (`ErrSelf`).

## Roles and permissions

Code checks **permissions**, never role names:

- Routes: `s.perm(auth.UsersManage, h.Index)` in `routes.go`.
- Handlers: `auth.UserFrom(ctx).Has(auth.UsersManage)`.
- Templates: `if auth.Can(ctx, auth.UsersManage) { … }` to show actions; `ui.Nav` items take a `Permission`.

`internal/auth/roles.go` defines them:

```go
const (
	AppUse      Permission = "app:use"      // every signed-in account, through Everyone
	UsersManage Permission = "users:manage"
)
var Everyone = []Permission{AppUse}
var Roles = map[Role][]Permission{
	SuperAdmin: {UsersManage},
	Admin:      {UsersManage},
}
```

A user holds any number of roles (the `user_roles` table) and has the union of their permissions plus `Everyone`'s. An account with no roles can use the app but not manage it.

**To add a capability:** add a `Permission` constant, grant it to the roles that need it in `Roles`, and check it on the routes and actions.

**To add a user type:** add a `Role` constant, its entry in `Roles`, and a label in `RoleLabels` (the order there is the order on `/admin/users`). No migration and no handler change is needed; admins can assign it at once. If roles must one day be edited at runtime, move the role → permission map into tables; handlers keep checking permissions and do not change.

## Importing users from another system

People keep their passwords when users move here from another app:

1. Write a one-off importer (an `app import-users` subcommand) that reads the old users and inserts them with `q.CreateUser(ctx, db.CreateUserParams{…})`: the old id (ids are text for this reason), email, name and the old password hash as `PasswordHash`. Map the old roles to ours with `q.AddUserRole`. Run it in `db.InTx`, and skip users whose email already exists, so it can run twice.
2. Make sure `legacy.go` has a verifier for the old hash format, with a test built from a real hash that system produced. Each verifier's comment says where the old system stored the hash.
3. After the import, people sign in with their old passwords, and each hash is rehashed to Argon2id on first use. Old sessions are not carried over; everyone signs in once.

**better-auth** (the `nextjs-web` template) is built in: scrypt with N=16384, r=16, p=1 and a 64-byte key, stored in better-auth's `account` table (`providerId = 'credential'`, column `password`) as `<32 hex salt>:<128 hex key>`. better-auth passes the salt to scrypt as its hex text, not the decoded bytes, and normalises the password to NFKC first. Its user ids and emails come from its `user` table, and admin-plugin roles from `user.role`.

## Changing auth

- Keep every rule in `internal/auth`; handlers in `internal/account` and `internal/users` only translate requests and errors.
- The tests in `internal/auth/service_test.go` pin the security properties: temporary passwords open no session, resets end sessions, the super admin is protected, imported hashes are upgraded, stored session ids are not tokens, and sign-in is rate limited. Keep them passing, and add one for each new rule.
