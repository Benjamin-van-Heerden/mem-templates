package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"

	"app/internal/config"
)

// smoke checks a running app end to end over HTTP: the public pages, the redirect of a protected page, sign-in as
// the super admin (credentials from the environment, never printed), and the signed-in pages. Agents run it instead
// of reading secrets or driving a browser.
//
//nolint:bodyclose,gosec // check closes every body; the URL is the one the developer passed
func smoke(ctx context.Context, base string, environ []string, stdout io.Writer) error {
	cfg, err := config.Load(environ)
	if err != nil {
		return err
	}
	base = strings.TrimRight(base, "/")
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

	check := func(name string, req *http.Request, wantStatus int, want func(*http.Response, string) error) error {
		res, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
		if res.StatusCode != wantStatus {
			return fmt.Errorf("%s: status %d, want %d", name, res.StatusCode, wantStatus)
		}
		if want != nil {
			if err := want(res, string(body)); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		fmt.Fprintln(stdout, "ok  ", name)
		return nil
	}
	get := func(path string) *http.Request {
		r, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+path, nil)
		return r
	}
	contains := func(s string) func(*http.Response, string) error {
		return func(_ *http.Response, body string) error {
			if !strings.Contains(body, s) {
				return fmt.Errorf("the page does not contain %q", s)
			}
			return nil
		}
	}
	redirectsTo := func(prefix string) func(*http.Response, string) error {
		return func(res *http.Response, _ string) error {
			if loc := res.Header.Get("Location"); !strings.HasPrefix(loc, prefix) {
				return fmt.Errorf("redirects to %q, want %s…", loc, prefix)
			}
			return nil
		}
	}

	form := url.Values{"email": {cfg.SuperAdmin.Email}, "password": {cfg.SuperAdmin.Password.Value()}, "next": {"/dashboard"}}
	login, _ := http.NewRequestWithContext(ctx, http.MethodPost, base+"/login", strings.NewReader(form.Encode()))
	login.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	steps := []error{
		check("health", get("/healthz"), http.StatusOK, contains("ok")),
		check("home page", get("/"), http.StatusOK, contains("Sign in")),
		check("signed-out /dashboard redirects to /login", get("/dashboard"), http.StatusSeeOther, redirectsTo("/login")),
		check("unknown page is 404", get("/no-such-page"), http.StatusNotFound, nil),
		check("super admin signs in", login, http.StatusSeeOther, redirectsTo("/dashboard")),
		check("/dashboard", get("/dashboard"), http.StatusOK, contains("Dashboard")),
		check("/notes", get("/notes"), http.StatusOK, contains("New note")),
		check("/admin/users", get("/admin/users"), http.StatusOK, contains(cfg.SuperAdmin.Email)),
	}
	if err := errors.Join(steps...); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "smoke test passed:", base)
	return nil
}
