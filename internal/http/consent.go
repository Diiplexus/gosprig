package httpserver

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

const (
	consentCookieName    = "consent_prefs"
	consentCookieVersion = 1
	consentCookieMaxAge  = 365 * 24 * 60 * 60
)

// ConsentPrefs is the first-party cookie payload for optional analytics.
type ConsentPrefs struct {
	V         int    `json:"v"`
	Analytics bool   `json:"analytics"`
	UpdatedAt string `json:"updated_at"`
}

// GPCEnabled reports whether the request carries Global Privacy Control.
func GPCEnabled(r *http.Request) bool {
	return strings.TrimSpace(r.Header.Get("Sec-GPC")) == "1"
}

// ReadConsentPrefs parses the consent_prefs cookie. ok is false when missing or invalid.
func ReadConsentPrefs(r *http.Request) (ConsentPrefs, bool) {
	c, err := r.Cookie(consentCookieName)
	if err != nil || strings.TrimSpace(c.Value) == "" {
		return ConsentPrefs{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(c.Value)
	if err != nil {
		raw = []byte(c.Value)
	}
	var prefs ConsentPrefs
	if err := json.Unmarshal(raw, &prefs); err != nil {
		return ConsentPrefs{}, false
	}
	if prefs.V != consentCookieVersion {
		return ConsentPrefs{}, false
	}
	return prefs, true
}

// AnalyticsAllowed reports whether optional analytics may run.
// Explicit analytics consent is required, and Sec-GPC: 1 always blocks it.
func AnalyticsAllowed(r *http.Request) bool {
	if GPCEnabled(r) {
		return false
	}
	prefs, ok := ReadConsentPrefs(r)
	return ok && prefs.Analytics
}

func writeConsentCookie(w http.ResponseWriter, prefs ConsentPrefs, secure bool) {
	if prefs.V == 0 {
		prefs.V = consentCookieVersion
	}
	if prefs.UpdatedAt == "" {
		prefs.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	raw, err := json.Marshal(prefs)
	if err != nil {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     consentCookieName,
		Value:    base64.RawURLEncoding.EncodeToString(raw),
		Path:     "/",
		MaxAge:   consentCookieMaxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   secure,
	})
}

func safeRedirectPath(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "/"
	}
	path, hash, _ := strings.Cut(raw, "#")
	if path == "" || !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") {
		return "/"
	}
	if strings.ContainsAny(path, "\\\r\n") || strings.ContainsAny(hash, "\\\r\n") {
		return "/"
	}
	if hash != "" {
		return path + "#" + hash
	}
	return path
}
