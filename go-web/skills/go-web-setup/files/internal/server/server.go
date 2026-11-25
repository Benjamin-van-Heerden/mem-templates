// Package server wires the app together: routes, middleware, and turning handler errors into responses.
package server

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"app/internal/auth"
	"app/internal/config"
	"app/internal/db"
)

// Deps is everything the handlers need, built once by serve() in cmd/app.
type Deps struct {
	Config  config.Config
	Log     *slog.Logger
	Pool    *pgxpool.Pool
	Auth    *auth.Service
	Version string
}

type Server struct {
	Deps
	q *db.Queries
}

// New returns the app's HTTP handler.
func New(d Deps) http.Handler {
	s := &Server{Deps: d, q: db.New(d.Pool)}
	return s.middleware(s.routes())
}
