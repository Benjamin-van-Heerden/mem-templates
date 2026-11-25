// Package dbtest gives tests a real, migrated Postgres. Main starts one embedded Postgres per test binary (a
// package's tests) and migrates a template database; New gives each test its own copy of it, dropped afterwards, so
// tests can run in parallel. The Postgres binaries are downloaded once and cached in ~/.embedded-postgres-go.
package dbtest

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	embeddedpostgres "github.com/fergusstrange/embedded-postgres/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"app/internal/db"
)

var (
	adminURL string
	counter  atomic.Int64
)

const template = "migrated"

// Main runs a package's tests against an embedded Postgres. Call it from TestMain: os.Exit(dbtest.Main(m)).
func Main(m *testing.M) int {
	code, err := run(m)
	if err != nil {
		fmt.Fprintln(os.Stderr, "dbtest:", err)
		return 1
	}
	return code
}

func run(m *testing.M) (int, error) {
	port, err := freePort()
	if err != nil {
		return 0, err
	}
	tmp, err := os.MkdirTemp("", "dbtest-")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(tmp)
	home, _ := os.UserHomeDir()
	pg := embeddedpostgres.NewDatabase(embeddedpostgres.DefaultConfig().
		Port(uint32(port)).
		RuntimePath(filepath.Join(tmp, "runtime")).
		DataPath(filepath.Join(tmp, "data")).
		CachePath(filepath.Join(home, ".embedded-postgres-go")).
		Logger(io.Discard))
	if err := pg.Start(); err != nil {
		return 0, fmt.Errorf("start embedded postgres: %w", err)
	}
	defer pg.Stop() //nolint:errcheck // the process exits next

	adminURL = fmt.Sprintf("postgres://postgres:postgres@127.0.0.1:%d/postgres?sslmode=disable", port)
	ctx := context.Background()
	if err := exec(ctx, "CREATE DATABASE "+template); err != nil {
		return 0, err
	}
	pool, err := db.Open(ctx, strings.Replace(adminURL, "/postgres?", "/"+template+"?", 1))
	if err != nil {
		return 0, err
	}
	err = db.Migrate(ctx, pool, slog.New(slog.DiscardHandler))
	pool.Close()
	if err != nil {
		return 0, err
	}
	return m.Run(), nil
}

// New returns a pool on a fresh copy of the migrated database, dropped when the test ends.
func New(t testing.TB) *pgxpool.Pool {
	t.Helper()
	if adminURL == "" {
		t.Fatal("dbtest.New needs TestMain to call dbtest.Main")
	}
	name := fmt.Sprintf("test_%d", counter.Add(1))
	ctx := context.Background()
	if err := exec(ctx, fmt.Sprintf("CREATE DATABASE %s TEMPLATE %s", name, template)); err != nil {
		t.Fatal(err)
	}
	pool, err := db.Open(ctx, strings.Replace(adminURL, "/postgres?", "/"+name+"?", 1))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		if err := exec(context.Background(), fmt.Sprintf("DROP DATABASE %s WITH (FORCE)", name)); err != nil {
			t.Error(err)
		}
	})
	return pool
}

func exec(ctx context.Context, sql string) error {
	conn, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	_, err = conn.Exec(ctx, sql)
	return err
}

func freePort() (int, error) {
	l, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}
