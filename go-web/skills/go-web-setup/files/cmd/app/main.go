// Command app is the web application: `app` serves it; the subcommands handle the database and checks.
//
//	app                       migrate, sync the super admin, and serve HTTP until SIGINT or SIGTERM
//	app migrate               apply pending migrations and exit
//	app db-init               create the database login and database (uses DATABASE_ADMIN_URL)
//	app new-migration <name>  write an empty migration in internal/db/migrations
//	app smoke <url>           check a running app end to end
package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

// version is set at build time: -ldflags "-X main.version=…".
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Environ(), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args, environ []string, stdout io.Writer) error {
	cmd := "serve"
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}
	switch cmd {
	case "serve":
		return serve(ctx, environ, stdout)
	case "migrate":
		return migrate(ctx, environ, stdout)
	case "db-init":
		return dbInit(ctx, environ, stdout)
	case "new-migration":
		if len(args) != 1 {
			return fmt.Errorf("usage: app new-migration <name>")
		}
		return newMigration(args[0], stdout)
	case "smoke":
		if len(args) != 1 {
			return fmt.Errorf("usage: app smoke <url>")
		}
		return smoke(ctx, args[0], environ, stdout)
	default:
		return fmt.Errorf("unknown command %q", cmd)
	}
}

func newLogger(development bool, w io.Writer) *slog.Logger {
	if development {
		return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: slog.LevelDebug}))
	}
	return slog.New(slog.NewJSONHandler(w, nil))
}
