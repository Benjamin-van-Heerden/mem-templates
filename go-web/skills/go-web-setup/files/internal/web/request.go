package web

import (
	"net"
	"net/http"
	"strings"
)

// ClientIP returns the caller's address. X-Forwarded-For is trusted only from a proxy on this machine (Caddy, or
// the dev proxy), which overwrites the header; from anywhere else it could be forged.
func ClientIP(r *http.Request) string {
	host := remoteHost(r)
	if FromLocalProxy(r) {
		if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
			parts := strings.Split(fwd, ",")
			return strings.TrimSpace(parts[len(parts)-1])
		}
	}
	return host
}

// FromLocalProxy reports whether the request came through a proxy on this machine, whose X-Forwarded-For and
// X-Request-ID headers can be trusted.
func FromLocalProxy(r *http.Request) bool {
	ip := net.ParseIP(remoteHost(r))
	return ip != nil && ip.IsLoopback()
}

func remoteHost(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// MaxFormBytes caps a form body; ParseForm reads at most this much.
const MaxFormBytes = 1 << 20

// ParseForm parses a POSTed form with a size limit.
func ParseForm(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, MaxFormBytes)
	if err := r.ParseForm(); err != nil {
		return BadRequest("The form could not be read.")
	}
	return nil
}
