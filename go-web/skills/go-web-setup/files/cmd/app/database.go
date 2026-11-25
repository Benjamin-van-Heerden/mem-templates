package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"app/internal/config"
	"app/internal/db"
)

func migrate(ctx context.Context, environ []string, stdout io.Writer) error {
	cfg, err := config.Load(environ)
	if err != nil {
		return err
	}
	return migrateWith(ctx, cfg, newLogger(cfg.Env == config.Development, stdout))
}

func migrateWith(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	pool, err := db.Open(ctx, cfg.MigrateURL())
	if err != nil {
		return err
	}
	defer pool.Close()
	return db.Migrate(ctx, pool, log)
}

func dbInit(ctx context.Context, environ []string, stdout io.Writer) error {
	cfg, err := config.Load(environ)
	if err != nil {
		return err
	}
	if cfg.DatabaseAdminURL == "" {
		return errors.New("DATABASE_ADMIN_URL is not set: db-init needs a login that may create roles and databases")
	}
	return db.Provision(ctx, cfg.DatabaseAdminURL.Value(), cfg.DatabaseURL.Value(), newLogger(true, stdout))
}

var migrationName = regexp.MustCompile(`^[a-z0-9_]+$`)

// newMigration writes an empty goose migration named after the current time, so migrations from different branches
// never share a number.
func newMigration(name string, stdout io.Writer) error {
	if !migrationName.MatchString(name) {
		return fmt.Errorf("migration name %q: use lowercase letters, digits and underscores", name)
	}
	path := filepath.Join("internal", "db", "migrations", time.Now().UTC().Format("20060102150405")+"_"+name+".sql")
	body := "-- +goose Up\n\n\n-- +goose Down\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil { //nolint:gosec // a source file, committed with the code
		return err
	}
	fmt.Fprintln(stdout, "created", path)
	return nil
}
