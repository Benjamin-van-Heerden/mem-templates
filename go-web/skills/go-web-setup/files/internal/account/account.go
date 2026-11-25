// Package account is signing in and out and changing one's own password. Accounts are created by admins
// (internal/users); there is no sign-up.
package account

import (
	"errors"
	"net/http"
	"strings"

	"app/internal/auth"
	"app/internal/web"
)

type Handlers struct {
	Auth *auth.Service
}

// LoginForm is what the login page shows and posts back.
type LoginForm struct {
	Email string
	Next  string
	Error string
	// Temporary is the admin-issued password, carried in the choose-a-password step so it can be checked again.
	Temporary string
}

// Login shows the login page, or sends a signed-in user on.
func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) error {
	next := auth.SafeNext(r.URL.Query().Get("next"))
	if auth.UserFrom(r.Context()) != nil {
		web.Redirect(w, r, next)
		return nil
	}
	return web.Render(w, r, http.StatusOK, LoginPage(LoginForm{Next: next}), LoginPage(LoginForm{Next: next}))
}

// SignIn checks the credentials. A temporary password opens no session; the page then asks for a new password.
func (h *Handlers) SignIn(w http.ResponseWriter, r *http.Request) error {
	if err := web.ParseForm(w, r); err != nil {
		return err
	}
	f := LoginForm{Email: strings.TrimSpace(r.PostFormValue("email")), Next: auth.SafeNext(r.PostFormValue("next"))}
	token, err := h.Auth.SignIn(r.Context(), f.Email, r.PostFormValue("password"), attempt(r))
	switch {
	case errors.Is(err, auth.ErrPasswordChangeRequired):
		f.Temporary = r.PostFormValue("password")
		return web.Render(w, r, http.StatusOK, LoginPage(f), LoginPage(f))
	case err != nil:
		return h.refuse(w, r, f, err)
	}
	h.Auth.SetSessionCookie(w, token)
	web.Redirect(w, r, f.Next)
	return nil
}

// ChooseNewPassword replaces a temporary password and opens the session.
func (h *Handlers) ChooseNewPassword(w http.ResponseWriter, r *http.Request) error {
	if err := web.ParseForm(w, r); err != nil {
		return err
	}
	f := LoginForm{Email: strings.TrimSpace(r.PostFormValue("email")), Next: auth.SafeNext(r.PostFormValue("next")), Temporary: r.PostFormValue("temporary")}
	if r.PostFormValue("password") != r.PostFormValue("confirm") {
		f.Error = "The two passwords differ."
		return web.Render(w, r, http.StatusUnprocessableEntity, LoginPage(f), LoginPage(f))
	}
	token, err := h.Auth.ChangeTemporaryPassword(r.Context(), f.Email, f.Temporary, r.PostFormValue("password"), attempt(r))
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			f.Temporary = ""
		}
		return h.refuse(w, r, f, err)
	}
	h.Auth.SetSessionCookie(w, token)
	web.SetFlash(w, "success", "Your password is set.")
	web.Redirect(w, r, f.Next)
	return nil
}

func (h *Handlers) refuse(w http.ResponseWriter, r *http.Request, f LoginForm, err error) error {
	switch {
	case errors.Is(err, auth.ErrRateLimited):
		f.Error = "Too many attempts. Wait a minute and try again."
		return web.Render(w, r, http.StatusTooManyRequests, LoginPage(f), LoginPage(f))
	case errors.Is(err, auth.ErrInvalidCredentials):
		f.Error = "That email and password do not match an account."
	case errors.Is(err, auth.ErrWeakPassword), errors.Is(err, auth.ErrSamePassword):
		f.Error = capitalise(err.Error()) + "."
	default:
		return err
	}
	return web.Render(w, r, http.StatusUnprocessableEntity, LoginPage(f), LoginPage(f))
}

// SignOut ends the session.
func (h *Handlers) SignOut(w http.ResponseWriter, r *http.Request) error {
	if u := auth.UserFrom(r.Context()); u != nil {
		if err := h.Auth.SignOut(r.Context(), u.SessionID); err != nil {
			return err
		}
	}
	h.Auth.ClearSessionCookie(w)
	web.Redirect(w, r, "/login")
	return nil
}

// PasswordForm is the change-password page's state.
type PasswordForm struct {
	Error string
}

// Password shows the change-password page.
func (h *Handlers) Password(w http.ResponseWriter, r *http.Request) error {
	return web.Render(w, r, http.StatusOK, PasswordPage(PasswordForm{}), PasswordPage(PasswordForm{}))
}

// ChangePassword changes the signed-in user's password and ends their other sessions.
func (h *Handlers) ChangePassword(w http.ResponseWriter, r *http.Request) error {
	if err := web.ParseForm(w, r); err != nil {
		return err
	}
	var f PasswordForm
	if r.PostFormValue("password") != r.PostFormValue("confirm") {
		f.Error = "The two new passwords differ."
		return web.Render(w, r, http.StatusUnprocessableEntity, PasswordPage(f), PasswordPage(f))
	}
	switch err := h.Auth.ChangePassword(r.Context(), auth.UserFrom(r.Context()), r.PostFormValue("current"), r.PostFormValue("password")); {
	case errors.Is(err, auth.ErrInvalidCredentials):
		f.Error = "The current password is not right."
	case errors.Is(err, auth.ErrWeakPassword), errors.Is(err, auth.ErrSamePassword):
		f.Error = capitalise(err.Error()) + "."
	case err != nil:
		return err
	default:
		web.SetFlash(w, "success", "Your password is changed. Other devices are signed out.")
		web.Redirect(w, r, "/dashboard")
		return nil
	}
	return web.Render(w, r, http.StatusUnprocessableEntity, PasswordPage(f), PasswordPage(f))
}

func attempt(r *http.Request) auth.Attempt {
	return auth.Attempt{IP: web.ClientIP(r), UserAgent: r.UserAgent()}
}

func capitalise(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
