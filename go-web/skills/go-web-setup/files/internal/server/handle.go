package server

import (
	"net/http"

	"app/internal/auth"
	"app/internal/ui"
	"app/internal/ui/components/toast"
	"app/internal/web"
)

// handle adapts a web.HandlerFunc: a returned error becomes a response through fail.
func (s *Server) handle(h web.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			s.fail(w, r, err)
		}
	})
}

// fail answers a request that went wrong: an error page for full requests, an error toast for htmx partial requests
// (with the main swap cancelled, so the page stays as it was). The cause is logged; only the safe message is shown.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	status, message := web.StatusOf(err)
	log := web.Log(r.Context())
	if status >= 500 {
		log.Error("request failed", "status", status, "err", err)
	} else {
		log.Info("request refused", "status", status, "err", err)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if web.IsPartial(r) {
		w.Header().Set("HX-Reswap", "none")
		w.WriteHeader(status)
		ui.Toast(toast.TypeError, message, "").Render(r.Context(), w) //nolint:errcheck // the response is already failing
		return
	}
	w.WriteHeader(status)
	ui.ErrorPage(status, message).Render(r.Context(), w) //nolint:errcheck // the response is already failing
}

// perm wraps h so only users with permission p reach it.
func (s *Server) perm(p auth.Permission, h web.HandlerFunc) http.Handler {
	return auth.RequirePermission(p, s.fail)(s.handle(h))
}
