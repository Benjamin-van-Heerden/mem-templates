package server

import (
	"net/http"

	"app/assets"
	"app/internal/account"
	"app/internal/auth"
	"app/internal/config"
	"app/internal/dashboard"
	"app/internal/home"
	"app/internal/notes"
	"app/internal/users"
	"app/internal/web"
)

// routes is the one list of every URL the app serves. Pages that need a signed-in user go through s.perm with the
// permission they need; nothing changes state on GET.
func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	acct := &account.Handlers{Auth: s.Auth}
	notesH := &notes.Handlers{Q: s.q}
	dash := &dashboard.Handlers{Q: s.q}
	usersH := &users.Handlers{Q: s.q, Auth: s.Auth}

	mux.Handle("GET /assets/", assets.Handler(s.Config.Env == config.Development))
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.Handle("GET /favicon.ico", http.RedirectHandler(assets.URL("img/logo.svg"), http.StatusMovedPermanently))

	// Public
	mux.Handle("GET /{$}", s.handle(home.Index))
	mux.Handle("GET /login", s.handle(acct.Login))
	mux.Handle("POST /login", s.handle(acct.SignIn))
	mux.Handle("POST /login/new-password", s.handle(acct.ChooseNewPassword))
	mux.Handle("POST /logout", s.handle(acct.SignOut))

	// Signed in
	mux.Handle("GET /dashboard", s.perm(auth.AppUse, dash.Index))
	mux.Handle("GET /account/password", s.perm(auth.AppUse, acct.Password))
	mux.Handle("POST /account/password", s.perm(auth.AppUse, acct.ChangePassword))
	mux.Handle("GET /notes", s.perm(auth.AppUse, notesH.Index))
	mux.Handle("POST /notes", s.perm(auth.AppUse, notesH.Create))
	mux.Handle("DELETE /notes/{id}", s.perm(auth.AppUse, notesH.Delete))

	// Admin
	mux.Handle("GET /admin/users", s.perm(auth.UsersManage, usersH.Index))
	mux.Handle("POST /admin/users", s.perm(auth.UsersManage, usersH.Create))
	mux.Handle("POST /admin/users/{id}/reset-password", s.perm(auth.UsersManage, usersH.ResetPassword))
	mux.Handle("POST /admin/users/{id}/roles", s.perm(auth.UsersManage, usersH.SetRoles))
	mux.Handle("DELETE /admin/users/{id}", s.perm(auth.UsersManage, usersH.Delete))

	mux.Handle("/", s.handle(func(w http.ResponseWriter, r *http.Request) error {
		return web.NotFound("There is no page at this address.")
	}))
	return mux
}

// healthz reports that the app runs and reaches its database, with the running version. The deploy agent and
// uptime checks use it.
func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if err := s.Pool.Ping(r.Context()); err != nil {
		http.Error(w, "database unreachable", http.StatusServiceUnavailable)
		return
	}
	w.Write([]byte("ok " + s.Version + "\n")) //nolint:errcheck // nothing to do if the client went away
}
