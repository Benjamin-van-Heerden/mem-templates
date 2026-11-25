// Package notes is the example feature: a per-user list with server-side search, sorting and paging, a form with
// validation, and deletion. It shows a feature's shape; replace it with the project's first real feature.
package notes

import (
	"net/http"
	"strconv"
	"strings"

	"app/internal/auth"
	"app/internal/db"
	"app/internal/ui"
	"app/internal/ui/components/toast"
	"app/internal/web"
)

type Handlers struct {
	Q *db.Queries
}

const (
	path   = "/notes"
	region = "notes-table"
)

// sorts are the keys the table may sort by; the first is the default.
var sorts = []string{"created", "title"}

// Form is the new-note form with its validation errors.
type Form struct {
	Title, Body string
	Errors      map[string]string
}

func (f *Form) validate() bool {
	f.Errors = map[string]string{}
	f.Title, f.Body = strings.TrimSpace(f.Title), strings.TrimSpace(f.Body)
	if f.Title == "" {
		f.Errors["title"] = "Give the note a title."
	} else if len(f.Title) > 200 {
		f.Errors["title"] = "Keep the title under 200 characters."
	}
	if len(f.Body) > 10_000 {
		f.Errors["body"] = "Keep the note under 10,000 characters."
	}
	return len(f.Errors) == 0
}

type listData struct {
	Query web.TableQuery
	Rows  []db.ListNotesRow
	Total int64
}

func (h *Handlers) list(r *http.Request) (listData, error) {
	user := auth.UserFrom(r.Context())
	q := web.ParseTableQuery(r.URL.Query(), sorts, true, 10)
	rows, err := h.Q.ListNotes(r.Context(), db.ListNotesParams{UserID: user.ID, Search: q.SearchPtr(), Sort: q.Sort, Descending: q.Descending, PageOffset: q.Offset(), PageSize: q.Limit()})
	if err != nil {
		return listData{}, err
	}
	total, err := h.Q.CountNotes(r.Context(), db.CountNotesParams{UserID: user.ID, Search: q.SearchPtr()})
	return listData{Query: q, Rows: rows, Total: total}, err
}

// Index is the notes page; a partial request (search, sort, page) gets only the table region.
func (h *Handlers) Index(w http.ResponseWriter, r *http.Request) error {
	d, err := h.list(r)
	if err != nil {
		return err
	}
	return web.Render(w, r, http.StatusOK, Page(d, Form{}), Table(d))
}

// Create adds a note. Invalid input re-renders the form with its errors and status 422, which htmx swaps in place.
func (h *Handlers) Create(w http.ResponseWriter, r *http.Request) error {
	if err := web.ParseForm(w, r); err != nil {
		return err
	}
	f := Form{Title: r.PostFormValue("title"), Body: r.PostFormValue("body")}
	if !f.validate() {
		return web.Render(w, r, http.StatusUnprocessableEntity, NewNoteForm(f), NewNoteForm(f))
	}
	if _, err := h.Q.CreateNote(r.Context(), db.CreateNoteParams{UserID: auth.UserFrom(r.Context()).ID, Title: f.Title, Body: f.Body}); err != nil {
		return err
	}
	if !web.IsPartial(r) {
		web.SetFlash(w, "success", "Note added")
		web.Redirect(w, r, path)
		return nil
	}
	// Answer with a fresh form, the refreshed table and a toast.
	r.URL.RawQuery = ""
	d, err := h.list(r)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	return templRender(w, r, NewNoteForm(Form{}), tableUpdate(d), ui.Toast(toast.TypeSuccess, "Note added", f.Title))
}

// Delete removes one of the user's notes. The id comes from the URL, but the query also matches the signed-in user,
// so nobody can delete someone else's note by changing it.
func (h *Handlers) Delete(w http.ResponseWriter, r *http.Request) error {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.NotFound("That note does not exist.")
	}
	n, err := h.Q.DeleteNote(r.Context(), db.DeleteNoteParams{ID: id, UserID: auth.UserFrom(r.Context()).ID})
	if err != nil {
		return err
	}
	if n == 0 {
		return web.NotFound("That note does not exist.")
	}
	// 200 with an empty body: htmx removes the row (hx-swap="delete"); a 204 would cancel the swap.
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	return ui.Toast(toast.TypeSuccess, "Note deleted", "").Render(r.Context(), w)
}
