package httpserver

import (
	"net"
	"net/http"
	"net/url"
	"strings"
)

func (s *Server) canonicalRedirect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		if !s.cfg.CanonicalRedirectEnabled() {
			next.ServeHTTP(w, r)
			return
		}
		wantHost := s.cfg.CanonicalHost()
		gotHost := requestHost(r)
		if wantHost == "" || gotHost == "" || strings.EqualFold(gotHost, wantHost) {
			next.ServeHTTP(w, r)
			return
		}
		target := canonicalRedirectURL(s.cfg.PublicURL(), r)
		if target == "" {
			next.ServeHTTP(w, r)
			return
		}
		http.Redirect(w, r, target, http.StatusMovedPermanently)
	})
}

func requestHost(r *http.Request) string {
	host := strings.TrimSpace(r.Host)
	if host == "" {
		host = strings.TrimSpace(r.URL.Host)
	}
	if host == "" {
		return ""
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		return strings.ToLower(h)
	}
	return strings.ToLower(strings.Trim(host, "[]"))
}

func canonicalRedirectURL(publicURL string, r *http.Request) string {
	origin := strings.TrimRight(strings.TrimSpace(publicURL), "/")
	if origin == "" {
		return ""
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return ""
	}
	path := safeCanonicalPath(r.URL.Path)
	target := origin + path
	if q := r.URL.RawQuery; q != "" {
		target += "?" + q
	}
	return target
}

func safeCanonicalPath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return "/"
	}
	if strings.ContainsAny(path, "\\\r\n") {
		return "/"
	}
	for strings.HasPrefix(path, "//") {
		path = path[1:]
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if strings.HasPrefix(path, "//") {
		return "/"
	}
	return path
}

// CanonicalRedirectEnabled reports whether non-canonical Host headers should 301.
// Redirects stay off when PUBLIC_URL is unset or points at localhost.
func (c Config) CanonicalRedirectEnabled() bool {
	if strings.TrimSpace(c.PublicOrigin) == "" {
		return false
	}
	host := c.CanonicalHost()
	return host != "" && !isLoopbackHost(host)
}

// CanonicalHost is the hostname from PUBLIC_URL, without a port.
func (c Config) CanonicalHost() string {
	parsed, err := url.Parse(c.PublicURL())
	if err != nil {
		return ""
	}
	host := parsed.Hostname()
	return strings.ToLower(host)
}

func isLoopbackHost(host string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "localhost" || host == "127.0.0.1" || host == "::1" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
