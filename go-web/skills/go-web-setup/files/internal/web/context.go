package web

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
)

type loggerKey struct{}

// WithLogger returns ctx carrying the request's logger (the server adds the request id to it).
func WithLogger(ctx context.Context, log *slog.Logger) context.Context {
	return context.WithValue(ctx, loggerKey{}, log)
}

// Log returns the request's logger, or the default logger outside a request.
func Log(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(loggerKey{}).(*slog.Logger); ok {
		return l
	}
	return slog.Default()
}

// FlashCookie carries one message across a redirect; the server shows it as a toast on the next full page.
const FlashCookie = "flash"

// SetFlash queues a toast for the next page, for actions that end in a redirect. kind is a toast type: "success",
// "info", "warning" or "error".
func SetFlash(w http.ResponseWriter, kind, message string) {
	http.SetCookie(w, &http.Cookie{Name: FlashCookie, Value: url.QueryEscape(kind + "|" + message), Path: "/", MaxAge: 60, HttpOnly: true, SameSite: http.SameSiteLaxMode}) //nolint:gosec // a flash message is not a secret
}

// TakeFlash reads and clears the flash cookie.
func TakeFlash(w http.ResponseWriter, r *http.Request) (kind, message string, ok bool) {
	c, err := r.Cookie(FlashCookie)
	if err != nil {
		return "", "", false
	}
	http.SetCookie(w, &http.Cookie{Name: FlashCookie, Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode}) //nolint:gosec // a flash message is not a secret
	v, err := url.QueryUnescape(c.Value)
	if err != nil {
		return "", "", false
	}
	kind, message, ok = strings.Cut(v, "|")
	return kind, message, ok
}
