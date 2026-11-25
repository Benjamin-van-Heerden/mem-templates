package config

import (
	"fmt"
	"strings"
	"testing"
)

func valid() []string {
	return []string{
		"APP_URL=http://localhost:8080",
		"DATABASE_URL=postgres://app:secret@localhost/app",
		"SUPER_ADMIN_EMAIL=admin@example.com",
		"SUPER_ADMIN_NAME=Admin",
		"SUPER_ADMIN_PASSWORD=correct-horse-battery",
	}
}

func TestLoadValid(t *testing.T) {
	cfg, err := Load(valid())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Env != Development || cfg.Addr != "127.0.0.1:8080" || cfg.SecureCookies() {
		t.Errorf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadReportsEveryProblem(t *testing.T) {
	_, err := Load([]string{"APP_ENV=production", "APP_URL=http://example.com"})
	if err == nil {
		t.Fatal("want an error")
	}
	for _, want := range []string{"DATABASE_URL", "SUPER_ADMIN_EMAIL", "SUPER_ADMIN_PASSWORD", "https"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not mention %s:\n%v", want, err)
		}
	}
}

func TestPortlessURLWinsInDevelopment(t *testing.T) {
	cfg, err := Load(append(valid(), "PORTLESS_URL=https://app.localhost:1355"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.URL != "https://app.localhost:1355" || !cfg.SecureCookies() {
		t.Errorf("URL = %s, secure = %v", cfg.URL, cfg.SecureCookies())
	}
}

func TestSecretsNeverPrint(t *testing.T) {
	cfg, err := Load(valid())
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{fmt.Sprintf("%v", cfg), fmt.Sprintf("%+v", cfg), fmt.Sprintf("%#v", cfg)} {
		if strings.Contains(s, "secret") || strings.Contains(s, "correct-horse") {
			t.Errorf("a secret printed: %s", s)
		}
	}
}
