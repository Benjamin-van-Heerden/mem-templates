// Package config is the only place that reads the environment. Each command in cmd/app calls Load once at start;
// everything else receives the Config it needs.
package config

import (
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"strings"

	"github.com/caarlos0/env/v11"
)

// Env names the environment the app runs in.
type Env string

const (
	Development Env = "development"
	Production  Env = "production"
)

// Secret is a string that never prints: logging a Config, or a Secret by mistake, shows [redacted].
type Secret string

func (Secret) String() string                 { return "[redacted]" }
func (s Secret) GoString() string             { return s.String() }
func (s Secret) MarshalText() ([]byte, error) { return []byte(s.String()), nil }

// Value returns the secret itself, for the one place that needs it.
func (s Secret) Value() string { return string(s) }

type Config struct {
	Env Env `env:"APP_ENV" envDefault:"development"`
	// URL is the app's public address, the origin browsers use. In development, PORTLESS_URL replaces it.
	URL string `env:"APP_URL,required"`
	// Addr is the address the HTTP server listens on. Caddy, or the dev proxy, sits in front of it.
	Addr string `env:"HTTP_ADDR" envDefault:"127.0.0.1:8080"`

	// DatabaseURL is the app's own login and database.
	DatabaseURL Secret `env:"DATABASE_URL,required,notEmpty"`
	// DatabaseMigrateURL, when set, is used for migrations instead of DatabaseURL: Neon's direct (unpooled) URL.
	DatabaseMigrateURL Secret `env:"DATABASE_MIGRATE_URL"`
	// DatabaseAdminURL may create logins and databases. Only `app db-init` reads it; the server ignores it.
	DatabaseAdminURL Secret `env:"DATABASE_ADMIN_URL"`

	SuperAdmin SuperAdmin `envPrefix:"SUPER_ADMIN_"`
}

// SuperAdmin is the one super admin account, kept in step with these variables at every start.
type SuperAdmin struct {
	Email    string `env:"EMAIL,required,notEmpty"`
	Name     string `env:"NAME,required,notEmpty"`
	Password Secret `env:"PASSWORD,required,notEmpty"`
}

// Load parses and validates the configuration from environ (os.Environ as KEY=value pairs). It reports every
// problem at once, so a bad environment is fixed in one go.
func Load(environ []string) (Config, error) {
	vars := make(map[string]string, len(environ))
	for _, kv := range environ {
		if k, v, ok := strings.Cut(kv, "="); ok {
			vars[k] = v
		}
	}
	var cfg Config
	err := env.ParseWithOptions(&cfg, env.Options{Environment: vars})
	if cfg.Env == Development && vars["PORTLESS_URL"] != "" {
		cfg.URL = vars["PORTLESS_URL"]
	}
	if verr := cfg.validate(); verr != nil {
		err = errors.Join(err, verr)
	}
	if err != nil {
		return Config{}, fmt.Errorf("configuration:\n%w", err)
	}
	cfg.URL = strings.TrimRight(cfg.URL, "/")
	return cfg, nil
}

// MigrateURL is the URL migrations connect with.
func (c Config) MigrateURL() string {
	if c.DatabaseMigrateURL != "" {
		return c.DatabaseMigrateURL.Value()
	}
	return c.DatabaseURL.Value()
}

// SecureCookies reports whether cookies get the Secure flag and the __Host- prefix: always, except on a plain
// http://localhost address in development.
func (c Config) SecureCookies() bool {
	return !strings.HasPrefix(c.URL, "http://")
}

func (c Config) validate() error {
	var errs []error
	if c.Env != Development && c.Env != Production {
		errs = append(errs, fmt.Errorf("APP_ENV must be %q or %q, not %q", Development, Production, c.Env))
	}
	if c.URL != "" {
		u, err := url.Parse(c.URL)
		switch {
		case err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https"):
			errs = append(errs, fmt.Errorf("APP_URL must be an absolute http(s) URL, not %q", c.URL))
		case u.Scheme == "http" && !isLocal(u.Hostname()):
			errs = append(errs, errors.New("APP_URL must use https unless it is a localhost address"))
		case c.Env == Production && isLocal(u.Hostname()):
			errs = append(errs, errors.New("APP_URL must be the public address in production, not localhost"))
		}
	}
	if c.SuperAdmin.Email != "" {
		if _, err := mail.ParseAddress(c.SuperAdmin.Email); err != nil {
			errs = append(errs, fmt.Errorf("SUPER_ADMIN_EMAIL is not an email address: %w", err))
		}
	}
	if p := c.SuperAdmin.Password; p != "" && len(p) < 12 {
		errs = append(errs, errors.New("SUPER_ADMIN_PASSWORD must be at least 12 characters"))
	}
	return errors.Join(errs...)
}

func isLocal(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1" || strings.HasSuffix(host, ".localhost")
}
