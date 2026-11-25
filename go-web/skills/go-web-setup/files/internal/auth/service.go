// Package auth is the app's own authentication and authorisation: Argon2id passwords (with verifiers for hashes
// imported from other systems), sessions in a cookie whose token is stored only as a hash, temporary passwords that
// must be replaced before a session exists, login rate limits, and role-based permissions (roles.go).
package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"app/internal/db"
)

const (
	// SessionDuration is how long a session lives without use. Every use more than RefreshAfter after the last
	// refresh extends it by SessionDuration again.
	SessionDuration = 7 * 24 * time.Hour
	RefreshAfter    = 24 * time.Hour
)

var (
	ErrInvalidCredentials     = errors.New("invalid email or password")
	ErrPasswordChangeRequired = errors.New("password change required")
	ErrRateLimited            = errors.New("too many attempts")
	ErrWeakPassword           = fmt.Errorf("password must be at least %d characters", MinPasswordLength)
	ErrSamePassword           = errors.New("the new password must differ from the old one")
	ErrEmailTaken             = errors.New("an account with this email already exists")
	ErrInvalidEmail           = errors.New("not a valid email address")
	ErrNameRequired           = errors.New("a name is required")
	ErrProtected              = errors.New("the super admin can only be changed through its environment variables")
	ErrUnknownRole            = errors.New("unknown or unassignable role")
	ErrSelf                   = errors.New("you cannot do this to your own account")
	ErrForbidden              = errors.New("you do not have permission to do this")
)

// Service holds the auth operations. One instance is shared by the whole app.
type Service struct {
	pool          *pgxpool.Pool
	q             *db.Queries
	secureCookies bool
	byIP          *limiter
	byEmail       *limiter
}

// NewService returns the auth service. secureCookies follows config.SecureCookies.
func NewService(pool *pgxpool.Pool, secureCookies bool) *Service {
	return &Service{
		pool:          pool,
		q:             db.New(pool),
		secureCookies: secureCookies,
		byIP:          newLimiter(6*time.Second, 10), // 10 attempts at once, then one every 6 s per address
		byEmail:       newLimiter(time.Minute, 5),    // 5 at once, then one a minute per account
	}
}

// Attempt is the request context of a sign-in, for rate limits and the session record.
type Attempt struct {
	IP        string
	UserAgent string
}

// SignIn checks an email and password and opens a session, returning the cookie's token. A temporary password is
// accepted but opens no session: it returns ErrPasswordChangeRequired, and the person must ChangeTemporaryPassword.
func (s *Service) SignIn(ctx context.Context, email, password string, a Attempt) (string, error) {
	email = normaliseEmail(email)
	if !s.byIP.allow(a.IP) || !s.byEmail.allow(email) {
		return "", ErrRateLimited
	}
	u, err := s.checkPassword(ctx, email, password)
	if err != nil {
		return "", err
	}
	if u.MustChangePassword {
		return "", ErrPasswordChangeRequired
	}
	return s.openSession(ctx, s.q, u.ID, a)
}

// ChangeTemporaryPassword replaces a temporary password with one the person chose, signs them out everywhere else
// and opens a session.
func (s *Service) ChangeTemporaryPassword(ctx context.Context, email, temporary, next string, a Attempt) (string, error) {
	email = normaliseEmail(email)
	if !s.byIP.allow(a.IP) || !s.byEmail.allow(email) {
		return "", ErrRateLimited
	}
	if err := checkNewPassword(temporary, next); err != nil {
		return "", err
	}
	u, err := s.checkPassword(ctx, email, temporary)
	if err != nil {
		return "", err
	}
	if !u.MustChangePassword {
		return "", ErrInvalidCredentials
	}
	var token string
	err = db.InTx(ctx, s.pool, func(q *db.Queries) error {
		if err := setPassword(ctx, q, u.ID, next, false); err != nil {
			return err
		}
		if err := q.DeleteUserSessions(ctx, u.ID); err != nil {
			return err
		}
		token, err = s.openSession(ctx, q, u.ID, a)
		return err
	})
	return token, err
}

// ChangePassword is a signed-in user changing their own password. Their other sessions end; this one stays.
func (s *Service) ChangePassword(ctx context.Context, user *User, current, next string) error {
	if err := checkNewPassword(current, next); err != nil {
		return err
	}
	if _, err := s.checkPassword(ctx, user.Email, current); err != nil {
		return err
	}
	return db.InTx(ctx, s.pool, func(q *db.Queries) error {
		if err := setPassword(ctx, q, user.ID, next, false); err != nil {
			return err
		}
		_, err := q.DeleteOtherSessions(ctx, db.DeleteOtherSessionsParams{UserID: user.ID, KeepID: user.SessionID})
		return err
	})
}

// checkPassword returns the account when the password matches, rehashing legacy or outdated hashes on the way.
func (s *Service) checkPassword(ctx context.Context, email, password string) (db.User, error) {
	u, err := s.q.GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && u.PasswordHash == nil) {
		VerifyPassword(password, dummyHash) //nolint:errcheck // spends the same time as a real check, so timing reveals nothing
		return db.User{}, ErrInvalidCredentials
	}
	if err != nil {
		return db.User{}, err
	}
	ok, rehash, err := VerifyPassword(password, *u.PasswordHash)
	if err != nil {
		return db.User{}, fmt.Errorf("verify password of %s: %w", u.ID, err)
	}
	if !ok {
		return db.User{}, ErrInvalidCredentials
	}
	if rehash {
		hash, err := HashPassword(password)
		if err != nil {
			return db.User{}, err
		}
		if err := s.q.SetPassword(ctx, db.SetPasswordParams{ID: u.ID, PasswordHash: &hash, MustChangePassword: u.MustChangePassword, TemporaryPassword: u.TemporaryPassword}); err != nil {
			return db.User{}, err
		}
	}
	return u, nil
}

func (s *Service) openSession(ctx context.Context, q *db.Queries, userID string, a Attempt) (string, error) {
	token, id := newToken()
	err := q.CreateSession(ctx, db.CreateSessionParams{ID: id, UserID: userID, ExpiresAt: time.Now().Add(SessionDuration), IP: a.IP, UserAgent: truncate(a.UserAgent, 300)})
	return token, err
}

// Session returns the user of a session token, or nil when the token is unknown or expired. refreshed reports that
// the expiry moved, so the cookie should be sent again.
func (s *Service) Session(ctx context.Context, token string) (u *User, refreshed bool, err error) {
	row, err := s.q.GetSession(ctx, sessionID(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if row.MustChangePassword {
		return nil, false, nil
	}
	roleNames, err := s.q.ListUserRoles(ctx, row.UserID)
	if err != nil {
		return nil, false, err
	}
	roles := make([]Role, len(roleNames))
	for i, r := range roleNames {
		roles[i] = Role(r)
	}
	u = &User{ID: row.UserID, Email: row.Email, Name: row.Name, Roles: roles, Permissions: PermissionsOf(roles), SessionID: row.ID}
	if time.Until(row.ExpiresAt) < SessionDuration-RefreshAfter {
		if err := s.q.TouchSession(ctx, db.TouchSessionParams{ID: row.ID, ExpiresAt: time.Now().Add(SessionDuration)}); err != nil {
			return nil, false, err
		}
		refreshed = true
	}
	return u, refreshed, nil
}

// SignOut ends one session.
func (s *Service) SignOut(ctx context.Context, sessionID string) error {
	return s.q.DeleteSession(ctx, sessionID)
}

// DeleteExpiredSessions removes ended sessions; run periodically.
func (s *Service) DeleteExpiredSessions(ctx context.Context) (int64, error) {
	return s.q.DeleteExpiredSessions(ctx)
}

func setPassword(ctx context.Context, q *db.Queries, userID, password string, temporary bool) error {
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	var plain *string
	if temporary {
		plain = &password
	}
	return q.SetPassword(ctx, db.SetPasswordParams{ID: userID, PasswordHash: &hash, MustChangePassword: temporary, TemporaryPassword: plain})
}

func checkNewPassword(old, next string) error {
	if len(next) < MinPasswordLength {
		return ErrWeakPassword
	}
	if old == next {
		return ErrSamePassword
	}
	return nil
}

func normaliseEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

func validateProfile(name, email string) error {
	if strings.TrimSpace(name) == "" {
		return ErrNameRequired
	}
	if a, err := mail.ParseAddress(email); err != nil || a.Address != email {
		return ErrInvalidEmail
	}
	return nil
}

func isUniqueViolation(err error) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pgErr.Code == "23505"
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func roleStrings(roles []Role) []string {
	out := make([]string, 0, len(roles))
	for _, r := range roles {
		if !slices.Contains(out, string(r)) {
			out = append(out, string(r))
		}
	}
	return out
}

// dummyHash is checked when an email is unknown, so a missing account takes as long as a wrong password.
var dummyHash, _ = HashPassword("not a real password, only for timing")
