// Package home is the public start page.
package home

import (
	"net/http"

	"app/internal/web"
)

func Index(w http.ResponseWriter, r *http.Request) error {
	return web.Render(w, r, http.StatusOK, Page(), Page())
}
