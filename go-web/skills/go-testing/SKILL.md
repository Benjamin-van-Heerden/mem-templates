---
name: go-testing
description: Testing in this project - stdlib testing with go-cmp and goquery, end-to-end handler tests through server.New and httptest, a real migrated Postgres per test from internal/dbtest (embedded Postgres), testing templ output, time with testing/synctest, and what to test for a new feature. Use when writing or running tests.
---

# Testing

`mise run test` runs `go test ./...`; CI runs it on every pull request and release. Tests use the standard `testing` package, `github.com/PuerkitoBio/goquery` for querying HTML, and `github.com/google/go-cmp/cmp` for comparing structs and slices (`if diff := cmp.Diff(want, got); diff != "" { t.Errorf("(-want +got):\n%s", diff) }`); add go-cmp with `go get github.com/google/go-cmp@v0.7.0` the first time a test needs it. No assertion library: a failing check says what it got and what it wanted with `t.Errorf`.

## Database tests

`internal/dbtest` gives each test a real, migrated Postgres:

```go
// main_test.go, once per package that touches the database
func TestMain(m *testing.M) { os.Exit(dbtest.Main(m)) }

// in a test
pool := dbtest.New(t)        // a fresh copy of the migrated database, dropped when the test ends
q := db.New(pool)
```

- `dbtest.Main` starts one embedded Postgres per test binary (`github.com/fergusstrange/embedded-postgres/v2`, Postgres 18) on a free port, and migrates a template database. The binaries are downloaded once into `~/.embedded-postgres-go` (CI caches that folder). No Docker, and no local Postgres needed.
- `dbtest.New` copies the template with `CREATE DATABASE … TEMPLATE`, which takes milliseconds, so tests can call `t.Parallel()`.
- Tests never touch the development or production database.

## End-to-end handler tests

Most behaviour is best tested through the real server. `internal/server/server_test.go` shows the helpers:

```go
srv, authService := newApp(t)                   // the whole app on a fresh database, with a super admin
c := client(t)                                  // a client with a cookie jar that does not follow redirects
signIn(t, srv, c, rootEmail, rootPassword)
res, doc := do(t, c, http.MethodPost, srv.URL+"/notes", url.Values{"title": {"  "}}, partial)
if res.StatusCode != http.StatusUnprocessableEntity { … }
if got := doc.Find("[data-slot=field-error]").Text(); … { … }
```

- `partial` adds `HX-Request: true` and `HX-Request-Type: partial`, as htmx 4 sends them, to test fragment responses.
- Test what the user would notice: status codes, redirects (`Location`, `HX-Redirect`), the elements on the page (by id, `data-slot`, `aria-*` or text), and what is in the database afterwards.
- For each new feature, test at least: signed out is sent to `/login`; a user without the permission gets 403; the main path works; invalid input gives 422 with the message; one user cannot reach another's data through an id.

## Unit tests

- Use table-driven tests for functions with several cases (`web.ParseTableQuery`, validation, formatting).
- Name tests after the behaviour: `TestTemporaryPasswordOpensNoSession`, not `TestSignIn2`.
- Use `t.Context()` for contexts, `t.TempDir()` for files, `t.Helper()` in helpers, and `t.Parallel()` wherever tests share nothing.
- Code with timers or tickers (jobs, rate limits, expiry) is tested inside `synctest.Test(t, func(t *testing.T) { … })` (`testing/synctest`, Go 1.25): time is virtual there, so a one-hour ticker runs instantly. `time.Sleep` in a test is a sign that synctest is missing.

## templ output

Render a component to a buffer and query it with goquery (`templ` skill). Prefer handler tests, which cover the component with real data, and keep component tests for logic inside templates (conditional columns, badges per status).

## Running

```sh
mise run test                                  # everything
go test ./internal/auth/ -run TemporaryPassword -v
go test -race ./...                            # after touching concurrent code
```
