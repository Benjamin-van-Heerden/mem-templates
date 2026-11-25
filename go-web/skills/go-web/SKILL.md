---
name: go-web
description: House guide to this Go web app (net/http, templ, htmx 4, sqlc on Postgres) - project layout, routes, middleware, handlers and their errors, full pages versus htmx fragments, forms, redirects, toasts, and adding a feature end to end. Use before writing or changing handlers, routes, pages or features; it takes precedence over general Go web knowledge.
---

# Go Web App Guide

One Go binary serves everything: server-rendered HTML from templ components, htmx 4 for partial updates, Postgres through sqlc, and its browser files embedded. There is no JavaScript build and no client-side framework.

Related house skills:

- `go`: Go conventions that hold in any package.
- `templ`: writing components; `htmx`: attributes, headers and patterns (htmx 4).
- `design-system`: tokens, shadcn-templ components, the shell, tables, stat cards and charts.
- `database`: Postgres, sqlc queries, goose migrations; `auth`: sessions, passwords, roles and permissions.
- `config`: settings from the environment; `background-jobs`: periodic work and caching.
- `go-testing`: tests; `deploy-vm`: releases and the server; `go-web-setup`: the starter files.

## Layout

The module is named `app`, so imports read `app/internal/auth`. Keep that name: nothing imports this module from outside, and every import in the skills stays valid.

```text
cmd/app/                 main: run(), the serve command and the db-init, migrate, new-migration and smoke subcommands
internal/server/         routes.go (every URL), middleware.go, handle.go (errors to responses), server.go (Deps)
internal/web/            what handlers share: HandlerFunc, errors, IsPartial/Render/Redirect, flash, TableQuery
internal/ui/             layouts (Base, Site, App), navigation (ui.Nav), tables, stat cards, charts, toasts
internal/ui/components/  shadcn-templ components, added with its CLI (design-system)
internal/<feature>/      one package per feature: handlers in <feature>.go, components in views.templ
internal/auth/           accounts, sessions, passwords, roles and permissions (auth skill)
internal/db/             open.go, migrate.go, provision.go; migrations/ and queries/; sqlc's generated code
internal/config/         the Config struct read from the environment (config skill)
internal/dbtest/         a real Postgres for tests (go-testing)
assets/                  css/app.css (Tailwind entry and tokens), js/app.js, vendor/ (htmx, ECharts, fonts), img/
```

A feature package holds its handlers, its views and any logic that is only its own. Code moves to `internal/web` or `internal/ui` only when a second feature needs it. Features do not import each other.

## Request flow

`server.New` wraps the mux in middleware, outermost first (`internal/server/middleware.go`):

1. Request id and a request-scoped logger (`web.Log(ctx)`), then the access log line.
2. Panic recovery: a panic becomes a logged 500.
3. Security headers: a strict Content-Security-Policy with a per-request nonce that templ adds to its scripts, `nosniff`, `Referrer-Policy`, `X-Frame-Options`, HSTS in production.
4. `http.CrossOriginProtection`: refuses cross-site POST, PUT, PATCH and DELETE using the browser's `Sec-Fetch-Site` and `Origin` headers. This is the CSRF protection; there are no tokens, so state never changes on GET.
5. The flash message, carried in a cookie across a redirect and shown as a toast.
6. The session: `auth.UserFrom(ctx)` is the signed-in user, or nil.

## Routes

`internal/server/routes.go` lists every URL in one place, with Go 1.22+ patterns (`"POST /notes"`, `"DELETE /notes/{id}"`, `r.PathValue("id")`). Pages that need a user are wrapped in `s.perm(permission, handler)`; public ones in `s.handle(handler)`.

```go
mux.Handle("GET /invoices", s.perm(auth.InvoicesRead, invoicesH.Index))
mux.Handle("POST /invoices", s.perm(auth.InvoicesWrite, invoicesH.Create))
```

Use full paths in one flat list. Do not mount sub-muxes with `http.StripPrefix`: it breaks links and `r.Pattern`. The catch-all `"/"` at the end returns the 404 page.

## Handlers

A handler is a method on its feature's `Handlers` struct, which holds what it needs (`*db.Queries`, `*auth.Service`):

```go
func (h *Handlers) Show(w http.ResponseWriter, r *http.Request) error {
	inv, err := h.Q.GetInvoice(r.Context(), db.GetInvoiceParams{ID: id, OwnerID: auth.UserFrom(r.Context()).ID})
	if errors.Is(err, db.ErrNoRows) {
		return web.NotFound("That invoice does not exist.")
	}
	if err != nil {
		return err
	}
	return web.Render(w, r, http.StatusOK, InvoicePage(inv), InvoiceDetail(inv))
}
```

Rules:

- **Return errors; never write them yourself.** `web.NotFound`, `web.Forbidden`, `web.BadRequest` and `web.TooManyRequests` carry a message the user sees. Any other error is logged with the request id and shown as a generic 500. `server.fail` renders the error page for full requests, and an error toast (with `HX-Reswap: none`) for htmx partial requests.
- **The user comes from the context.** Take ids of things the user owns from `auth.UserFrom(r.Context())`, and put the owner in every query (`WHERE id = @id AND user_id = @user_id`), so changing an id in the URL never reaches someone else's data.
- **Parse forms with `web.ParseForm`.** It caps the body at 1 MB. Validate in the feature (a `Form` struct with a `validate` method and an `Errors` map), and re-render the form with status 422 when it fails.
- **Log through `web.Log(r.Context())`** so lines carry the request id.

## Full pages and fragments

htmx 4 sends `HX-Request-Type: partial` when it wants a fragment and `full` for boosted navigation, `hx-select` and back/forward restores. `web.Render(w, r, status, page, fragment)` picks one, sets `Vary: HX-Request-Type`, and marks fragments `no-store`. Every URL that htmx can push into the address bar must also serve the full page, because a reload or a shared link asks for it.

- **Navigation is boosted.** `<body hx-boost:inherited="true">` turns links and plain forms into htmx requests for the full page. The response replaces the body, with no full reload and the same URL rules. A boosted form can answer with a normal 303 redirect.
- **Partial updates** (search, sort, paging, inline forms) target a region by id and get only that region back. See `design-system` for tables and the `htmx` skill for attributes.
- **Extra updates in one response:** add `<hx-partial hx-target="#id" hx-swap="outerHTML">…</hx-partial>` blocks after the main fragment. `ui.Toast(kind, title, description)` is one of these, aimed at the toast region.
- **Redirect after an action:** use `web.Redirect(w, r, url)`. It sends `HX-Redirect` to a non-boosted htmx request (fetch would follow a 303 silently and swap the next page into the form's target) and 303 otherwise. Use `web.SetFlash(w, kind, message)` first to show a toast on the next page.
- **Deleting a row with `hx-swap="delete"`:** answer 200 with an empty body (or just a toast). A 204 cancels the swap.

## Adding a feature

1. **Schema:** `mise run db:new <name>` and write the additive migration (`database`).
2. **Queries:** add them to `internal/db/queries/<entity>.sql`, then `mise run gen`.
3. **Permissions:** add a constant to `internal/auth/roles.go` and grant it to roles (`auth`). Use `auth.AppUse` when every signed-in account may use it.
4. **The feature:** create `internal/<feature>/` with `<feature>.go` (a `Handlers` struct with handler methods) and `views.templ` (the page and its fragments, built on `ui.App` and the components). `internal/notes` is the worked example: a table with search, sort and paging, an inline form with 422 validation, and deletion.
5. **Routes:** register them in `internal/server/routes.go` with `s.perm`, and construct the `Handlers` there.
6. **Navigation:** add an entry to `ui.Nav` in `internal/ui/ui.go`, with its lucide icon and permission.
7. **Tests:** an end-to-end test through `server.New` for the permission and the main path (`go-testing`).
8. **Check:** `mise run gen`, `mise run lint` and `mise run test`, then look at the page in `mise run dev` at desktop and phone widths, in light and dark.

Remove the `notes` example once the first real feature exists. Notes are used in more places than its package:

- `internal/notes/`, its routes in `routes.go` and its `ui.Nav` entry;
- `internal/db/queries/notes.sql`, whose `NoteTotals` and `NotesPerDay` also feed `internal/dashboard`: give the dashboard the new feature's figures in the same change;
- the `/notes` check in `cmd/app/smoke.go`, and the tests in `internal/server/server_test.go`: point them at the new feature's pages;
- the table: a migration with `DROP TABLE notes`. Before the first production release it can ship with the code change; after it, follow `additive-migrations`: remove the code in one release and drop the table in the next.

## Commands

| Task | What it does |
| --- | --- |
| `mise run dev` | templ watch with browser reload, Tailwind watch and the component bundle watch, served through portless (`PORTLESS=0`: http://localhost:7331) |
| `mise run gen` | templ, sqlc, the component JS bundle and the CSS |
| `mise run fmt` / `lint` | templ and Go formatting / format check, stale generated code, vet, golangci-lint |
| `mise run test` | every test, Postgres tests on an embedded Postgres |
| `mise run build` / `build:linux` | `bin/app` for this machine / `bin/app-linux-amd64` for the server |
| `mise run smoke [url]` | checks a running app end to end with the super admin from `.env`, without printing it |
| `mise run db:init` / `db:migrate` / `db:new <name>` | create the database and login / migrate / new migration |
| `mise run vendor` | download the pinned browser files in `assets/vendor/SOURCES` |

mise applies `.env` over the environment of every tool it runs, so a variable set on the command line loses to the same variable in `.env`. Keep per-run settings such as `HTTP_ADDR` out of `.env`.
