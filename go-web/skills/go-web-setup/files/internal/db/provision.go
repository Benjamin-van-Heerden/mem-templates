package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Provision creates the login and database named in appURL, using adminURL (a role that may create roles and
// databases). It is idempotent: what exists is left alone, apart from setting the login's password to the one in
// appURL. The running app never holds adminURL; only `app db-init` uses it.
func Provision(ctx context.Context, adminURL, appURL string, log *slog.Logger) error {
	app, err := pgx.ParseConfig(appURL)
	if err != nil {
		return fmt.Errorf("parse DATABASE_URL: %w", err)
	}
	if app.User == "" || app.Database == "" {
		return errors.New("DATABASE_URL must name a user and a database")
	}
	conn, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		return fmt.Errorf("connect with DATABASE_ADMIN_URL: %w", err)
	}
	defer conn.Close(ctx)

	role := pgx.Identifier{app.User}.Sanitize()
	var exists bool
	if err := conn.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = $1)", app.User).Scan(&exists); err != nil {
		return err
	}
	verb := "ALTER ROLE"
	if !exists {
		verb = "CREATE ROLE"
	}
	// Role options cannot be bound as parameters, so the password is quoted as a literal.
	password := "'" + strings.ReplaceAll(app.Password, "'", "''") + "'"
	if _, err := conn.Exec(ctx, fmt.Sprintf("%s %s WITH LOGIN PASSWORD %s", verb, role, password)); err != nil {
		return fmt.Errorf("%s: %w", strings.ToLower(verb), err)
	}
	log.Info("login ready", "role", app.User, "created", !exists)

	if err := conn.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)", app.Database).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		if _, err := conn.Exec(ctx, fmt.Sprintf("CREATE DATABASE %s OWNER %s", pgx.Identifier{app.Database}.Sanitize(), role)); err != nil {
			return fmt.Errorf("create database: %w", err)
		}
	}
	log.Info("database ready", "database", app.Database, "created", !exists)
	return nil
}
