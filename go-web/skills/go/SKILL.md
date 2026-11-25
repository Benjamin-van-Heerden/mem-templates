---
name: go
description: Go conventions for this project, independent of the web - what the toolchain already enforces and what it leaves to us, package design and naming, errors, context, interfaces, dependency wiring, goroutines, generics, comments, linting, formatting and upgrading Go. Use when writing or reviewing any Go code.
---

# Go

Go settles a lot by itself. These rules cover what it leaves open, drawn from Effective Go, the Go Code Review Comments wiki, Google's Go style guide and go.dev's module layout page. The `golang-standards/project-layout` repository is not an official standard; do not copy its layout.

## What the toolchain already enforces

- One formatting style: `mise run fmt` (gofmt and goimports through golangci-lint, `templ fmt` for templates).
- Unused imports and variables are compile errors, and packages cannot import each other in a circle.
- `internal/` packages cannot be imported from outside the module.
- Capitalisation decides what a package exports: `Handlers` is visible, `handlers` is not.
- `go vet` and golangci-lint (`mise run lint`, configured in `.golangci.yml`) catch common mistakes: unchecked errors, unclosed bodies, misuse of `errors`, insecure cookies, and more.

## Packages

- **Organise by feature, not by layer.** `internal/notes` holds the notes handlers and views; there is no `internal/handlers` or `internal/models`.
- **Name packages with short, plain, lower-case nouns:** `auth`, `notes`, `web`. Never `util`, `common`, `helpers` or `base`.
- **Avoid stutter.** The package name is part of every use: `auth.Service`, not `auth.AuthService`; `db.Open`, not `db.OpenDB`.
- **Keep files focused, and split a file past about 500 lines** by responsibility (types, queries, views), not mechanically.
- **Start shallow.** Add a sub-package only for a real boundary that a second caller needs.

## Errors

- **Return errors; do not panic** for anything a caller could handle. A panic is for a programming error.
- **Wrap with context when passing an error up:** `fmt.Errorf("load invoice %d: %w", id, err)`. The message reads as a chain from the outside in, in lower case, without "failed to".
- **Handle an error once:** either return it or log it, never both. Handlers return errors and the server logs them (`go-web`).
- **Compare with `errors.Is(err, ErrX)`** for sentinel errors. Match a type with `errors.AsType[*T](err)` (Go 1.26) or `errors.As`. Never compare messages, and never use `==` on errors that may be wrapped.
- **Define sentinel errors as package variables** (`var ErrEmailTaken = errors.New("…")`) when callers must tell cases apart.

## Context

- `ctx context.Context` is the first parameter of every function that does I/O or may block. Never store it in a struct.
- Pass the request's context down (`r.Context()`); queries, HTTP calls and anything slow must stop when it is cancelled.
- Give external calls their own deadline: `ctx, cancel := context.WithTimeout(ctx, 30*time.Second); defer cancel()`.
- Use context values only for request-scoped data that crosses APIs: the user, the logger, the CSP nonce. Each gets an unexported key type and a typed accessor (`auth.UserFrom`).

## Types and interfaces

- **Accept interfaces, return concrete types.** Define an interface where it is used, not where it is implemented, and only when there are two implementations or a test needs one.
- **Make zero values useful,** and use constructors (`NewService(pool, …)`) when a type needs dependencies.
- **Wire dependencies explicitly.** `serve()` in `cmd/app/serve.go` builds everything once (config, pool, services) and passes it down (`server.Deps`); the other commands in `cmd/app` build what they need the same way. No package-level mutable state, no `init()` with side effects, no global database handle.
- **Generics are for code that is truly the same over several types** (a slice helper, a cache). Prefer concrete types otherwise.

## Concurrency

- Every goroutine has an owner that stops it: start it with `wg.Go(func() { … })` (Go 1.25), stop it through a context, and wait for it on shutdown. `cmd/app/serve.go` shows the pattern.
- Protect shared maps with a `sync.Mutex` kept next to the data, or use a channel. Run `go test -race ./...` when you touch concurrent code.
- Do not start goroutines in request handlers for work that outlives the request; see `background-jobs`.

## Comments and naming

- Doc comments on exported identifiers start with the name: `// Open connects to …`. Comment the why, constraints and surprises, not what the next line does.
- Use short names in small scopes (`r`, `w`, `q`, `u`) and descriptive names for package-level identifiers. Initialisms keep their case: `ID`, `URL`, `HTTP`.
- Line length is free; break lines for structure, not for a column limit.

## Go versions and modernising

- mise pins Go in `mise.toml`, and `go.mod`'s `go` line must match it; the onboard check warns when they disagree.
- To upgrade, change both, run `go mod tidy`, then `go fix ./...`. Since Go 1.26, `go fix` rewrites code to current idioms (the modernizers), for example `wg.Go`, `min`/`max`, `slices` and `maps`. Review its diff, then run `mise run lint` and `mise run test`.
- Upgrade dependencies with `go get -u ./...` (or `go get <module>@<version>` for one) and `go mod tidy`. Run the tests and read the release notes of anything with a new major or minor version.
