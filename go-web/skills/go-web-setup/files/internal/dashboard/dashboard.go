// Package dashboard is the signed-in start page: headline figures and a chart. Replace the example figures with the
// app's own.
package dashboard

import (
	"net/http"
	"strconv"

	"app/internal/auth"
	"app/internal/db"
	"app/internal/ui"
	"app/internal/web"
)

type Handlers struct {
	Q *db.Queries
}

type data struct {
	Total, LastWeek int64
	Chart           ui.ChartProps
}

func (h *Handlers) Index(w http.ResponseWriter, r *http.Request) error {
	user := auth.UserFrom(r.Context())
	totals, err := h.Q.NoteTotals(r.Context(), user.ID)
	if err != nil {
		return err
	}
	days, err := h.Q.NotesPerDay(r.Context(), db.NotesPerDayParams{UserID: user.ID, Days: 14})
	if err != nil {
		return err
	}
	labels, counts := make([]string, len(days)), make([]int64, len(days))
	for i, d := range days {
		labels[i], counts[i] = d.Day.Format("2 Jan"), d.Notes
	}
	chart := ui.ChartProps{
		ID:    "notes-per-day",
		Class: "h-64",
		Label: "Notes added per day over the last 14 days",
		Option: map[string]any{
			"grid":    map[string]any{"left": 8, "right": 8, "top": 16, "bottom": 8, "containLabel": true},
			"tooltip": map[string]any{"trigger": "axis"},
			"xAxis":   map[string]any{"type": "category", "data": labels},
			"yAxis":   map[string]any{"type": "value", "minInterval": 1},
			"series":  []any{map[string]any{"name": "Notes", "type": "bar", "data": counts, "itemStyle": map[string]any{"borderRadius": 4}}},
		},
	}
	d := data{Total: totals.Total, LastWeek: totals.LastWeek, Chart: chart}
	return web.Render(w, r, http.StatusOK, Page(d), Page(d))
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
