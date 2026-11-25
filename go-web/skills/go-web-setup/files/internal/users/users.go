// Package users is user management for admins (auth.UsersManage): creating accounts with a temporary password,
// resetting passwords, assigning roles and deleting accounts. The rules live in internal/auth; this is the UI.
package users

import (
	"errors"
	"net/http"
	"slices"

	"app/internal/auth"
	"app/internal/db"
	"app/internal/ui"
	"app/internal/ui/components/toast"
	"app/internal/web"
)

type Handlers struct {
	Q    *db.Queries
	Auth *auth.Service
}

const region = "users"

// Form is the new-account form.
type Form struct {
	Name, Email string
	Roles       []auth.Role
	Errors      map[string]string
}

func (h *Handlers) Index(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.Q.ListUsers(r.Context())
	if err != nil {
		return err
	}
	return web.Render(w, r, http.StatusOK, Page(rows, Form{}), Table(rows))
}

func (h *Handlers) Create(w http.ResponseWriter, r *http.Request) error {
	if err := web.ParseForm(w, r); err != nil {
		return err
	}
	f := Form{Name: r.PostFormValue("name"), Email: r.PostFormValue("email"), Roles: roles(r), Errors: map[string]string{}}
	_, err := h.Auth.CreateUser(r.Context(), auth.UserFrom(r.Context()), auth.NewAccount{Name: f.Name, Email: f.Email, Roles: f.Roles})
	switch {
	case errors.Is(err, auth.ErrNameRequired):
		f.Errors["name"] = "Enter a name."
	case errors.Is(err, auth.ErrInvalidEmail):
		f.Errors["email"] = "Enter a valid email address."
	case errors.Is(err, auth.ErrEmailTaken):
		f.Errors["email"] = "An account with this email already exists."
	case err != nil:
		return mapErr(err)
	}
	if len(f.Errors) > 0 {
		return web.Render(w, r, http.StatusUnprocessableEntity, NewUserForm(f), NewUserForm(f))
	}
	return h.respond(w, r, "Account created", "Copy the temporary password from the list and give it to "+f.Name+".", NewUserForm(Form{}))
}

func (h *Handlers) ResetPassword(w http.ResponseWriter, r *http.Request) error {
	if _, err := h.Auth.ResetPassword(r.Context(), auth.UserFrom(r.Context()), r.PathValue("id")); err != nil {
		return mapErr(err)
	}
	return h.respond(w, r, "Password reset", "The account is signed out. Copy the new temporary password from the list.", nil)
}

func (h *Handlers) SetRoles(w http.ResponseWriter, r *http.Request) error {
	if err := web.ParseForm(w, r); err != nil {
		return err
	}
	if err := h.Auth.SetRoles(r.Context(), auth.UserFrom(r.Context()), r.PathValue("id"), roles(r)); err != nil {
		return mapErr(err)
	}
	return h.respond(w, r, "Roles saved", "", nil)
}

func (h *Handlers) Delete(w http.ResponseWriter, r *http.Request) error {
	if err := h.Auth.DeleteUser(r.Context(), auth.UserFrom(r.Context()), r.PathValue("id")); err != nil {
		return mapErr(err)
	}
	return h.respond(w, r, "Account deleted", "", nil)
}

// respond answers an action: main is swapped into the requesting element's target (nil for none), the user table is
// replaced, and a toast confirms. A request without htmx is sent back to the page instead.
func (h *Handlers) respond(w http.ResponseWriter, r *http.Request, title, description string, main templComponent) error {
	if !web.IsPartial(r) {
		web.SetFlash(w, "success", title)
		web.Redirect(w, r, "/admin/users")
		return nil
	}
	rows, err := h.Q.ListUsers(r.Context())
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if main == nil {
		w.Header().Set("HX-Reswap", "none")
	} else if err := main.Render(r.Context(), w); err != nil {
		return err
	}
	if err := tableUpdate(rows).Render(r.Context(), w); err != nil {
		return err
	}
	return ui.Toast(toast.TypeSuccess, title, description).Render(r.Context(), w)
}

func roles(r *http.Request) []auth.Role {
	var out []auth.Role
	for _, v := range r.PostForm["role"] {
		if !slices.Contains(out, auth.Role(v)) {
			out = append(out, auth.Role(v))
		}
	}
	return out
}

// mapErr turns the auth service's refusals into errors the user sees.
func mapErr(err error) error {
	switch {
	case errors.Is(err, auth.ErrProtected):
		return web.Forbidden("The super admin is managed through the server's settings, not here.")
	case errors.Is(err, auth.ErrSelf):
		return web.Forbidden("You cannot change your own roles or delete your own account.")
	case errors.Is(err, auth.ErrUnknownRole):
		return web.BadRequest("That role cannot be assigned.")
	case errors.Is(err, auth.ErrForbidden):
		return web.Forbidden("You do not have permission to manage users.")
	case errors.Is(err, db.ErrNoRows):
		return web.NotFound("That account does not exist.")
	}
	return err
}
