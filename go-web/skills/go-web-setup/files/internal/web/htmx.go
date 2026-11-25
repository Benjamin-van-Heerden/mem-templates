package web

import (
	"net/http"

	"github.com/a-h/templ"
)

// IsPartial reports whether htmx asked for a fragment: HX-Request-Type is "partial". Boosted links and forms,
// hx-select, HX-Location and back/forward restores all send "full" and get the whole page (htmx 4; history
// restores do not even send HX-Request).
func IsPartial(r *http.Request) bool {
	return r.Header.Get("HX-Request-Type") == "partial"
}

// Render writes page for full requests and fragment for htmx partial requests, with the headers that keep a
// fragment out of the browser's and proxies' caches. Pass the same component twice when there is no difference.
func Render(w http.ResponseWriter, r *http.Request, status int, page, fragment templ.Component) error {
	w.Header().Add("Vary", "HX-Request-Type")
	c := page
	if IsPartial(r) {
		c = fragment
		w.Header().Set("Cache-Control", "no-store")
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	return c.Render(r.Context(), w)
}

// Redirect sends the browser to url after an action. A non-boosted htmx request gets HX-Redirect (a full page load):
// fetch would follow a 303 silently and swap the next page into the form's target. Boosted and plain requests get
// 303 See Other.
func Redirect(w http.ResponseWriter, r *http.Request, url string) {
	if r.Header.Get("HX-Request") == "true" && r.Header.Get("HX-Boosted") != "true" {
		w.Header().Set("HX-Redirect", url)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, url, http.StatusSeeOther)
}
