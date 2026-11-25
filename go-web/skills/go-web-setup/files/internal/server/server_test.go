package server

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"

	"app/internal/auth"
	"app/internal/config"
	"app/internal/dbtest"
)

const (
	rootEmail    = "root@example.com"
	rootPassword = "root-password-1"
)

// newApp starts the whole app on a fresh database and returns its URL and a signed-out client.
func newApp(t *testing.T) (*httptest.Server, *auth.Service) {
	t.Helper()
	pool := dbtest.New(t)
	log := slog.New(slog.DiscardHandler)
	authService := auth.NewService(pool, false)
	if err := authService.SyncSuperAdmin(context.Background(), auth.SuperAdminAccount{Email: rootEmail, Name: "Root", Password: rootPassword}, log); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(nil)
	srv.Config.Handler = New(Deps{Config: config.Config{Env: config.Production, URL: srv.URL}, Log: log, Pool: pool, Auth: authService, Version: "test"})
	t.Cleanup(srv.Close)
	return srv, authService
}

func client(t *testing.T) *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func do(t *testing.T, c *http.Client, method, url string, form url.Values, headers map[string]string) (*http.Response, *goquery.Document) {
	t.Helper()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, _ := http.NewRequestWithContext(t.Context(), method, url, body)
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res, doc
}

func signIn(t *testing.T, srv *httptest.Server, c *http.Client, email, password string) {
	t.Helper()
	res, _ := do(t, c, http.MethodPost, srv.URL+"/login", url.Values{"email": {email}, "password": {password}, "next": {"/dashboard"}}, nil)
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("sign in as %s: status %d", email, res.StatusCode)
	}
}

var partial = map[string]string{"HX-Request": "true", "HX-Request-Type": "partial"}

func TestSignedOutIsSentToLogin(t *testing.T) {
	t.Parallel()
	srv, _ := newApp(t)
	res, _ := do(t, client(t), http.MethodGet, srv.URL+"/notes?sort=title", nil, nil)
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/login?next=%2Fnotes%3Fsort%3Dtitle" {
		t.Errorf("status %d, location %q", res.StatusCode, res.Header.Get("Location"))
	}
	// An htmx request gets HX-Redirect instead, since fetch would follow a 303 silently.
	res, _ = do(t, client(t), http.MethodGet, srv.URL+"/notes", nil, partial)
	if res.Header.Get("HX-Redirect") == "" {
		t.Errorf("htmx request: no HX-Redirect (status %d)", res.StatusCode)
	}
}

func TestPartialRequestsGetTheFragment(t *testing.T) {
	t.Parallel()
	srv, _ := newApp(t)
	c := client(t)
	signIn(t, srv, c, rootEmail, rootPassword)

	res, doc := do(t, c, http.MethodGet, srv.URL+"/notes", nil, nil)
	if res.StatusCode != http.StatusOK || doc.Find("nav[aria-label=Main]").Length() == 0 {
		t.Fatalf("full page: status %d, shell missing", res.StatusCode)
	}
	res, doc = do(t, c, http.MethodGet, srv.URL+"/notes?q=x", nil, partial)
	if doc.Find("nav[aria-label=Main]").Length() != 0 || doc.Find("#notes-table").Length() != 1 {
		t.Error("the partial response is not just the table region")
	}
	if !strings.Contains(res.Header.Get("Vary"), "HX-Request-Type") {
		t.Errorf("Vary = %q", res.Header.Get("Vary"))
	}
}

func TestInvalidFormIs422WithErrors(t *testing.T) {
	t.Parallel()
	srv, _ := newApp(t)
	c := client(t)
	signIn(t, srv, c, rootEmail, rootPassword)
	res, doc := do(t, c, http.MethodPost, srv.URL+"/notes", url.Values{"title": {"  "}}, partial)
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status %d", res.StatusCode)
	}
	if got := doc.Find("[data-slot=field-error]").Text(); !strings.Contains(got, "title") {
		t.Errorf("error text %q", got)
	}
}

func TestCrossSiteRequestsAreRefused(t *testing.T) {
	t.Parallel()
	srv, _ := newApp(t)
	c := client(t)
	signIn(t, srv, c, rootEmail, rootPassword)
	res, _ := do(t, c, http.MethodPost, srv.URL+"/notes", url.Values{"title": {"forged"}}, map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.example"})
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("cross-site POST: status %d", res.StatusCode)
	}
}

func TestMembersCannotManageUsers(t *testing.T) {
	t.Parallel()
	srv, authService := newApp(t)
	ctx := context.Background()
	root := &auth.User{ID: "x", Permissions: auth.PermissionsOf([]auth.Role{auth.SuperAdmin})}
	temporary, err := authService.CreateUser(ctx, root, auth.NewAccount{Name: "Mia", Email: "mia@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := authService.ChangeTemporaryPassword(ctx, "mia@example.com", temporary, "mias-own-password", auth.Attempt{}); err != nil {
		t.Fatal(err)
	}
	c := client(t)
	signIn(t, srv, c, "mia@example.com", "mias-own-password")
	if res, _ := do(t, c, http.MethodGet, srv.URL+"/admin/users", nil, nil); res.StatusCode != http.StatusForbidden {
		t.Errorf("/admin/users: status %d", res.StatusCode)
	}
	_, doc := do(t, c, http.MethodGet, srv.URL+"/dashboard", nil, nil)
	if doc.Find(`nav a[href="/admin/users"]`).Length() != 0 {
		t.Error("the navigation shows Users to a member")
	}
}
