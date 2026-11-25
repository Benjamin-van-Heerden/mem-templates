package notes

import (
	"net/http"

	"github.com/a-h/templ"
)

// templRender writes several components into one response, in order.
func templRender(w http.ResponseWriter, r *http.Request, cs ...templ.Component) error {
	for _, c := range cs {
		if err := c.Render(r.Context(), w); err != nil {
			return err
		}
	}
	return nil
}
