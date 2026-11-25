package auth

import (
	"net/http"
	"net/url"
	"time"

	"app/internal/web"
)

// CookieName is the session cookie's name: with the __Host- prefix (which browsers accept only with Secure, Path=/
// and no Domain) on https, plain on http://localhost in development.
func (s *Service) CookieName() string {
	if s.secureCookies {
		return "__Host-session"
	}
	return "session"
}

// SetSessionCookie sends the session token.
func (s *Service) SetSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure is set whenever the app is served over https (config.SecureCookies)
		Name: s.CookieName(), Value: token, Path: "/", MaxAge: int(SessionDuration / time.Second),
		HttpOnly: true, Secure: s.secureCookies, SameSite: http.SameSiteLaxMode,
	})
}

// ClearSessionCookie removes the session cookie.
func (s *Service) ClearSessionCookie(w http.ResponseWriter) {
	//nolint:gosec // Secure as in SetSessionCookie
	http.SetCookie(w, &http.Cookie{Name: s.CookieName(), Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: s.secureCookies, SameSite: http.SameSiteLaxMode})
}

// LoadSession puts the signed-in user, if any, into the request context. It never refuses a request; RequireUser
// and RequirePermission do. A database error is passed to fail rather than treated as signed out, so an outage
// never clears valid cookies.
func (s *Service) LoadSession(fail func(http.ResponseWriter, *http.Request, error)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie(s.CookieName())
			if err != nil || c.Value == "" {
				next.ServeHTTP(w, r)
				return
			}
			u, refreshed, err := s.Session(r.Context(), c.Value)
			if err != nil {
				fail(w, r, err)
				return
			}
			if u == nil {
				s.ClearSessionCookie(w)
				next.ServeHTTP(w, r)
				return
			}
			if refreshed {
				s.SetSessionCookie(w, c.Value)
			}
			next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), u)))
		})
	}
}

// RequirePermission lets the request through only for a signed-in user with permission p. Anyone signed out is sent
// to the login page and brought back afterwards; a signed-in user without p gets 403.
func RequirePermission(p Permission, fail func(http.ResponseWriter, *http.Request, error)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u := UserFrom(r.Context())
			if u == nil {
				web.Redirect(w, r, LoginURL(r))
				return
			}
			if !u.Has(p) {
				fail(w, r, web.Forbidden("You do not have access to this page."))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// LoginURL is the login page with a return address: the page the request came from (for htmx requests, the page the
// browser shows), so the user lands back where they were.
func LoginURL(r *http.Request) string {
	back := r.URL.RequestURI()
	if cur := r.Header.Get("HX-Current-URL"); cur != "" {
		if u, err := url.Parse(cur); err == nil {
			back = u.RequestURI()
		}
	}
	return "/login?next=" + url.QueryEscape(back)
}

// SafeNext returns next when it is a path on this site, and "/dashboard" otherwise, so a login link cannot send
// people to another site.
func SafeNext(next string) string {
	u, err := url.Parse(next)
	if err != nil || next == "" || u.IsAbs() || u.Host != "" || len(next) < 1 || next[0] != '/' || (len(next) > 1 && (next[1] == '/' || next[1] == '\\')) {
		return "/dashboard"
	}
	return next
}
