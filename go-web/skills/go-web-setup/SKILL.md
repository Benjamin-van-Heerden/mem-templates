---
name: go-web-setup
description: The verified starter app for this template's stack (Go 1.27, net/http, templ, htmx 4, shadcn-templ, Tailwind 4, pgx with sqlc, goose, own auth with roles) - what files/ contains, how a new project is created from it, which parts tools generate instead, and how to add a missing piece to an existing project. Use when following the template's setup, or when a project lacks part of the starter wiring.
---

# Project Setup

`files/` holds a small working app on this stack:

- typed configuration;
- Postgres with migrations, sqlc queries and `db-init`;
- auth with the super admin, roles, permissions, temporary passwords and rate limits;
- the signed-in shell with light and dark mode;
- user management;
- an example feature (`notes`) with a searchable, sortable, paged table and an inline form;
- a dashboard with stat cards and an ECharts chart;
- end-to-end tests;
- CI;
- the mise tasks for development.

It was built and exercised end to end with Go 1.27.4, templ v0.3.1118, shadcn-templ v2.0.1 (`base-nova`), htmx 4.0.2, ECharts 6.1.0, Tailwind 4.3.5, sqlc 1.31.1, pgx 5.13.0, goose 3.30.1 and Postgres 18:

- `mise run gen`, `lint`, `test` and `build:linux` passed;
- `mise run smoke` passed;
- in a browser: sign-in, the temporary-password step, permission gating, the notes table (search, sort, paging, back and forward, delete), validation with 422, role changes in a dialog, light and dark mode with the chart redrawn, the phone layout.

Copy files rather than retyping them. The `notes` feature shows a feature's shape; replace it with the project's first real feature.

## New project

`mem init --template go-web` puts the template's setup in `.mem/setup.md`, and onboard walks through it step by step. Its steps copy `files/` and run the commands below.

## What `files/` contains

- **`go.mod`, `go.sum`:** module `app` (keep the name; nothing imports the app from outside), with the pinned versions and the `tool` lines for templ and shadcn-templ.
- **`mise.toml`:** the pinned tools (Go, Tailwind, sqlc, golangci-lint), `.env` loading and every task (`go-web` lists them). Also `scripts/dev.sh` (the dev loop behind `mise run dev`) and `scripts/vendor.sh` (`mise run vendor`).
- **`sqlc.yaml`, `.golangci.yml`, `.gitignore`, `.env.example`, `components.json`:** shadcn-templ's config, with its aliases pointing at `internal/ui/components` and `internal/ui/utils`.
- **`.github/workflows/ci.yml`:** generated code current, lint, tests and the Linux build, on pull requests and pushes to `test` and `main`.
- **`cmd/app/`:** `run()`, `serve` (migrate, sync the super admin, serve, the session cleanup job, graceful shutdown), and the `db-init`, `migrate`, `new-migration` and `smoke` subcommands.
- **`internal/config`, `internal/web`, `internal/server`:** configuration, the shared handler plumbing, and the routes and middleware (`go-web`).
- **`internal/db`:** `open.go`, `migrate.go`, `provision.go`, `migrations/` and `queries/`. sqlc's generated files are made by `mise run gen`.
- **`internal/dbtest`:** the test database (`go-testing`).
- **`internal/auth`, `internal/account`, `internal/users`:** auth and its UI (`auth`).
- **`internal/ui`:** layouts and shell, navigation, the table, stat, chart, toast and copy helpers (`design-system`).
- **`internal/home`, `internal/dashboard`, `internal/notes`:** the public home page, the dashboard, and the example feature.
- **`assets/`:**
  - `assets.go` (embedding and cache headers)
  - `css/app.css` (Tailwind entry: shadcn's `base-nova` neutral tokens plus the project additions: fonts, backgrounds, the htmx indicator)
  - `js/app.js` (theme toggle, copy buttons, charts)
  - `img/logo.svg` (a placeholder)
  - `vendor/SOURCES` (the pinned browser files)

**Not included, because tools produce them:**

- `internal/ui/components/**` and `internal/ui/utils/` (shadcn-templ's `init` and `add`);
- `assets/css/tw-animate.css` and `assets/css/shadcn-tailwind.css` (`init`);
- `assets/vendor/*.js` and `*.woff2` (`mise run vendor`, then committed);
- `*_templ.go` and sqlc's `internal/db/{models,queries,*.sql}.go` (`mise run gen`, then committed);
- `assets/css/output.css` and `assets/js/shadcn-templ-*.js` (`mise run gen`, ignored by Git).

## Creating the app (the setup's commands)

```sh
cp -R .agents/skills/go-web-setup/files/. .
mise trust && mise install
go tool shadcn-templ init --preset nova --css assets/css/app.css --force
go tool shadcn-templ add alert avatar badge button card dialog dropdown-menu empty field icon input label native-select pagination separator sheet skeleton table textarea toast tooltip
mise run vendor
mise run gen && go mod tidy
```

`init --force` is needed because `components.json` already exists. It keeps the file's aliases and `app.css`'s content, and adds the two shared stylesheets and `internal/ui/utils`. Run `gen` before any `go run`: until templ and sqlc have generated their files, the app does not compile.

## Development URLs with portless

`mise run dev` runs `scripts/dev.sh` under `npx -y portless@0.18.1 run`.

- **How it fits together:** portless gives the checkout a stable HTTPS URL (`https://<repository folder>.localhost:1355`; a worktree gets `<branch>.` in front) and passes `PORT` and `PORTLESS_URL`. templ's live-reload proxy listens on `PORT`, the app on `PORT + 1000`, and the app takes its URL from `PORTLESS_URL`.
- **Without portless:** `PORTLESS=0 mise run dev` serves at http://localhost:7331 (templ's proxy) with the app on 8331.
- **The shared proxy:** portless's proxy is shared by every project on the machine. When routes answer 502 or 404, run `npx -y portless@0.18.1 doctor`, and check that the running proxy (`lsof -nP -iTCP:1355 -sTCP:LISTEN`) is the same portless version. A proxy left running by another project with an older version may not route this one; restarting it (`npx -y portless@0.18.1 proxy stop`, then `mise run dev`) is the user's call, since other projects use it.
- **First run:** the first portless proxy on a machine trusts a local certificate authority and may ask for the user's password. That step is the user's.

## Adding a piece to an existing project

Each piece is independent. Copy its files, add what it needs to `go.mod` (`go get <module>@<version>` with the version in `files/go.mod`), and read its skill.

| Piece | Files | Skill |
| --- | --- | --- |
| Typed configuration | `internal/config/` | `config` |
| Handler plumbing and server | `internal/web/`, `internal/server/`, `cmd/app/` | `go-web` |
| Database | `internal/db/` (without the generated files), `sqlc.yaml`, `internal/dbtest/` | `database`, `go-testing` |
| Auth and user management | `internal/auth/`, `internal/account/`, `internal/users/`, `internal/db/migrations/00001_auth.sql`, `internal/db/queries/{users,sessions}.sql` | `auth` |
| UI shell and helpers | `internal/ui/*.go`, `internal/ui/*.templ`, `assets/`, `components.json` | `design-system` |
| Tooling | `mise.toml`, `scripts/`, `.golangci.yml`, `.github/workflows/ci.yml` | `go-web` |
| Deployment | the `deploy-vm` skill's `files/` | `deploy-vm` |
