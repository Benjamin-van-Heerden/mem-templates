---
name: config
description: The typed configuration convention (internal/config with caarlos0/env) that makes the app refuse to start on missing or invalid settings - the Config struct and its tags, secrets that never print, validation, .env and mise in development, systemd in production, and adding a variable. Use when adding, renaming or reading a setting or environment variable.
---

# Configuration

Settings come from environment variables, parsed by `config.Load` (`internal/config/config.go`) once at the start of each command in `cmd/app` (`serve()` for the server) into a `config.Config`, which is passed to whatever needs it. Nothing else reads `os.Getenv`.

```go
type Config struct {
	Env         Env    `env:"APP_ENV" envDefault:"development"`
	URL         string `env:"APP_URL,required"`
	Addr        string `env:"HTTP_ADDR" envDefault:"127.0.0.1:8080"`
	DatabaseURL Secret `env:"DATABASE_URL,required,notEmpty"`
	SuperAdmin  SuperAdmin `envPrefix:"SUPER_ADMIN_"`
	…
}
```

- Parsing uses **caarlos0/env v11**. The tags: `env:"NAME"`; options `required`, `notEmpty`, `file` (the variable holds a path, and the value is read from that file, which suits systemd credentials), `expand`, `unset`; `envDefault:"…"`; `envPrefix:"X_"` for nested structs; `envSeparator:","` for slices. Types: strings, numbers, bools, `time.Duration` (`"30s"`), `url.URL`, slices, and anything with `UnmarshalText`.
- **Every problem is reported at once.** `Load` joins the parser's errors with `validate()`'s, so a bad environment is fixed in one pass, and the app does not start.
- **Cross-field rules** go in `validate()`: production needs an https `APP_URL` that is not localhost, the super admin's email must parse, and so on.
- **Secrets use the `config.Secret` type.** It prints as `[redacted]` in logs, `%v`, `%+v` and `%#v`, and `.Value()` gives the real string at the one place that needs it. A test checks that no secret prints.
- **In development, `PORTLESS_URL` replaces `APP_URL`,** so each checkout and worktree gets its own URL.

## Where values come from

| Environment | Source |
| --- | --- |
| Development | `.env` (from `.env.example`, never committed), loaded by mise for every task and tool (`_.file = ".env"` in `mise.toml`) |
| Tests | `config.Load` with a slice of `KEY=value` strings; nothing reads the real environment |
| Production | `/etc/<app>/env`, read by systemd (`EnvironmentFile=`), readable by root only (`deploy-vm`) |

mise applies `.env` over the environment of every tool it starts, so a variable set on the command line loses to the same variable in `.env`. Keep per-run settings such as `HTTP_ADDR` out of `.env`; `mise run dev` sets that one itself.

## Adding a variable

1. Add the field to `Config` (or a nested struct) with the strictest type and tags that fit: `required,notEmpty` for anything the app cannot run without, `Secret` for credentials, `time.Duration` or `int` rather than strings.
2. Add any cross-field rule to `validate()`, and a case to `config_test.go`.
3. Add it to `.env.example` with a comment saying what it is and where the value comes from, and to your `.env`.
4. Add it to the server's `/etc/<app>/env` before the release that needs it ships; the app refuses to start without it.
5. Pass the value down from `serve()` in `cmd/app/serve.go`; do not hand the whole `Config` to code that needs one value.

**Optional integrations** (an SMTP server, an API key) are fields without `required`, and code treats the zero value as "not configured". Say so in `.env.example`.
