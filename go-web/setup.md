# Setup: go-web

Turns this repository into a working Go web app: Go 1.27 with mise, templ, htmx 4, shadcn-templ on Tailwind 4, Postgres through pgx and sqlc, goose migrations, its own auth with one super admin, roles and temporary passwords, a responsive signed-in shell in light and dark, and CI on GitHub. The verified starter files are in `.agents/skills/go-web-setup/files/`, and the template's skills explain each part (`go-web-setup`, `go-web`, `database`, `auth`, `design-system`, `config`).

Deployment is not part of this setup; the `deploy-vm` skill covers it when the user wants it.

Run commands from the repository root. Steps marked **(you)** need the user: ask for what the step names, then continue. Tick a step's box when its "Done when" holds, and commit.

Never read or print secrets (passwords, connection strings, tokens) to check something: `mise run smoke` signs in with the credentials in `.env` without showing them. Checks that need eyes on a page are the user's.

## [ ] 1. Copy the starter app and install the tools

If `go.mod` already exists, the project has code of its own: stop and ask the user how to combine it with the starter (the `go-web-setup` skill's table lists the pieces).

```sh
cp -R .agents/skills/go-web-setup/files/. .
mise trust && mise install
go tool shadcn-templ init --preset nova --css assets/css/app.css --force
go tool shadcn-templ add alert avatar badge button card dialog dropdown-menu empty field icon input label native-select pagination separator sheet skeleton table textarea toast tooltip
mise run vendor
mise run gen && go mod tidy
```

If mise is missing, the user installs it (https://mise.jdx.dev). `init --force` keeps `components.json`'s aliases and the content of `app.css`. `mise run vendor` downloads htmx, ECharts and the fonts listed in `assets/vendor/SOURCES` and checks their checksums.

Then set the project's checks in `.mem/config.toml`, so `mem check` and promotions run them:

```toml
[checks]
commands = ["mise run lint", "mise run test"]
```

Done when: `mise run lint` reports 0 issues, `mise run test` passes (the first run downloads an embedded Postgres), `internal/ui/components/` has the components, `assets/vendor/` has the four files, and `.mem/config.toml` has the checks.

## [ ] 2. Where Postgres runs (you)

Ask the user which of these the app will use:

- **Postgres on the app's server** (the default). In development a local Postgres, with one database and one login per app; in production the server's Postgres, the same way. If no Postgres runs locally (`pg_isready`), the user installs one (Postgres 18; on macOS, for example, `postgresql@18` from Homebrew or Postgres.app) and starts it.
- **Neon.** One Neon project per app, a `dev` branch for development and `main` for production. Create the project and branch with the Neon CLI (`neon projects create`, `neon branches create --name dev`) after the user has logged in with `neon auth`.

Record the choice in `.mem/docs/data.md`, which onboard prints every session:

```markdown
# Data

- App database: Postgres on the app's server (local Postgres in development), created with `mise run db:init`.
```

Done when: a Postgres is reachable (local `pg_isready`, or the Neon branch exists) and `.mem/docs/data.md` records the choice.

## [ ] 3. Settings, database and super admin (you)

Ask for the super admin's email and name. Then write `.env` from `.env.example`, with them and with generated secrets, without printing the secrets (every command in `cmd/app` refuses to start until the `SUPER_ADMIN_*` variables are set):

```sh
cp .env.example .env
python3 - "$(basename "$PWD" | tr -c 'a-z0-9_\n' '_')" "<email>" "<name>" <<'EOF'
import re, secrets, sys
name, email, admin = sys.argv[1:4]
env = open(".env").read()
def put(key, value):
    global env
    env = re.sub(rf"^{key}=.*$", lambda _: f"{key}={value}", env, flags=re.M)
put("DATABASE_URL", f"postgres://{name}:{secrets.token_hex(16)}@localhost:5432/{name}?sslmode=disable")
put("SUPER_ADMIN_EMAIL", email)
put("SUPER_ADMIN_NAME", admin)
put("SUPER_ADMIN_PASSWORD", secrets.token_hex(12))
open(".env", "w").write(env)
EOF
```

- **Local Postgres:** set `DATABASE_ADMIN_URL` to a login that may create roles and databases. With Homebrew's Postgres on macOS that is the user's own account: `postgres://<macOS user>@localhost:5432/postgres?sslmode=disable`. Then run `mise run db:init`.
- **Neon:** set `DATABASE_URL` to the `dev` branch's pooled URL and `DATABASE_MIGRATE_URL` to its direct URL (`neon connection-string dev --pooled` and without `--pooled`), and leave `DATABASE_ADMIN_URL` empty.

Tell the user that their initial password is `SUPER_ADMIN_PASSWORD` in `.env`. Then start the app once with `PORTLESS=0 mise run dev` in the background, and check it in another shell:

```sh
mise run smoke http://localhost:7331
```

The app migrates and creates the super admin at start. Stop it afterwards.

Done when: `mise run smoke http://localhost:7331` passes, and starting the app a second time logs no migration and no super-admin creation.

## [ ] 4. The development URL (you)

`mise run dev` serves the app through portless at this checkout's URL: `https://<repository folder>.localhost:1355`, with `<branch>.` in front in a Git worktree. portless needs its proxy running on this machine; one proxy serves every project. `lsof -nP -iTCP:1355 -sTCP:LISTEN` shows whether it runs. If nothing listens, **(you)** the user starts it once; it adds a local certificate authority to the system trust store and may ask for their password:

```sh
npx -y portless@0.18.1 proxy start --port 1355 --https
```

If a proxy from another project already listens and routes answer 502 or 404, run `npx -y portless@0.18.1 doctor` and tell the user. Restarting a shared proxy is theirs to decide. Then, with `mise run dev` running in the background:

```sh
npx -y portless@0.18.1 get "$(basename "$PWD")"   # this checkout's URL
mise run smoke                                      # without a URL it checks that one
```

Stop `mise run dev` afterwards.

Done when: `mise run smoke` passes against the portless URL, or the user has chosen to work with `PORTLESS=0` and that is recorded in `.mem/docs/data.md`.

## [ ] 5. Branding (you)

Ask the user for the app's name and logo, then the design questions, and apply the answers:

- **Name:** `AppName` in `internal/ui/ui.go`.
- **Logo:** an SVG is best. Save it as `assets/img/logo.svg`; it is used in the rail, the public header, the login page and the browser tab.
- **Corners:** sharp (`--radius: 0rem`), slightly rounded (`0.375rem`) or rounded (`0.625rem`), in `:root` in `assets/css/app.css`.
- **Colours:** either a shadcn-templ preset from https://shadcn-templ.com/create (`go tool shadcn-templ apply <code> --only theme --yes`), or an accent of their own: set `--primary` (and `--ring`, `--sidebar-primary`) in `:root` and `.dark` to the brand colour in `oklch()`, with `--primary-foreground` readable on it.
- **Fonts:** Geist and Geist Mono by default. For others, add their woff2 files to `assets/vendor/SOURCES` (Fontsource on jsDelivr has most families, as `@fontsource-variable/<name>@<version>/files/<name>-latin-wght-normal.woff2`), run `mise run vendor`, and change the `@font-face` rules and `--font-sans`, `--font-mono` and `--font-heading` in `app.css`.
- **Light, dark or both:** for one only, write `<html lang="en" class="dark">` (or no class, for light) in `ui.Base` (`internal/ui/layout.templ`), remove `@themeScript()` there and `@ThemeToggle()` from both headers, and remove the theme toggle and `prefers-color-scheme` listeners from `assets/js/app.js`.
- **Signed-in background:** a dot grid (`bg-dot-grid`, the default) or a diagonal hatch (`bg-hatch`), on the shell's root `<div>` in `ui.App`.

Record the decisions in `.mem/docs/design.md`, which onboard prints every session:

```markdown
# Design decisions

- Name: Ledger
- Logo: assets/img/logo.svg
- Corners: slightly rounded (--radius: 0.375rem)
- Colours: shadcn-templ preset b2D0wqNxT (stone, teal accent)
- Fonts: Geist (interface), Geist Mono (code)
- Theme: light and dark, following the system until the user chooses
- Signed-in background: dot grid (bg-dot-grid)
```

Done when: the logo and name show in the rail, the home page, the login page and the browser tab; the tokens hold the answers; `.mem/docs/design.md` records them; and the user is happy with screenshots of `/login` and `/dashboard`, in each theme the app offers.

## [ ] 6. Home and login pages

Keep both small. Replace the placeholder sentence in `internal/home/views.templ` with a one- or two-sentence description of the app, keeping the logo and the sign-in button. The login page (`internal/account/views.templ`) needs only the logo and the card. Public pages may use bespoke markup, but only on the tokens (`design-system`).

Done when: both pages look right to the user at desktop and phone widths.

## [ ] 7. Roles and user management (you)

Roles are `super_admin` (exactly one, from `SUPER_ADMIN_*`) and `admin`; an account without roles can use the app but not manage it. Permissions live in `internal/auth/roles.go`, and the app checks permissions, never role names (`auth`). Ask the user whether the app needs other kinds of user now (for example `editor` or `viewer`), and add them as the `auth` skill describes.

Admins never type passwords. Creating an account, and every reset, gives a temporary password that `/admin/users` shows with a copy button until it is used; signing in with it asks the person to choose their own password first.

Done when: **(you)** signed in as the super admin, the user creates an account on `/admin/users` and copies its temporary password. Signing in with it asks for a new password and then opens `/dashboard`. The temporary password is gone from `/admin/users`. An account without roles does not see Users in the navigation and gets "You do not have access to this page." on `/admin/users`.

## [ ] 8. Dashboard and navigation (you)

The shell is the icon rail with tooltips on desktop, the header with the page title, the theme toggle and the user menu, and a sheet menu on phones. Add each app page to `ui.Nav` in `internal/ui/ui.go` with a lucide icon and its permission. Ask the user what the dashboard should show first, and replace the example figures and chart with the app's own once there is data. Remove the `notes` example when the first real feature exists (`go-web`, Adding a feature, lists everything that uses it).

Done when: the user has seen the dashboard at desktop and phone widths, with the rail, tooltips, sheet menu and chosen background.

## [ ] 9. GitHub and CI

The repository must be on GitHub with everything committed. Push through mem's flow (`mem sync`, and `mem promote staging` when the user wants a preview). `.github/workflows/ci.yml` runs on pull requests and pushes to `test` and `main`.

```sh
gh run list --limit 3     # the latest CI runs
gh run watch              # follow one
```

Done when: CI passes on GitHub. Then delete this file, commit and push: the project is set up. When the user wants the app on a server, follow the `deploy-vm` skill.
