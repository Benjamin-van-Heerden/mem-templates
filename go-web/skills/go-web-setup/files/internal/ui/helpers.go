package ui

import (
	"fmt"
	"maps"
	"net/http"

	"github.com/a-h/templ"
)

// mergeAttrs combines attribute sets; later sets win.
func mergeAttrs(sets ...templ.Attributes) templ.Attributes {
	out := templ.Attributes{}
	for _, s := range sets {
		maps.Copy(out, s)
	}
	return out
}

func statusText(status int) string {
	return fmt.Sprintf("%d · %s", status, http.StatusText(status))
}
