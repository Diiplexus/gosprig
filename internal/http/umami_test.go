package httpserver

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testUmamiID = "0190e2fa-e480-4f3f-a044-1f13dda897fc"

func TestUmamiDisabledByDefault(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if strings.Contains(body, "cloud.umami.is") || strings.Contains(body, "data-website-id") {
		t.Fatal("landing must not load Umami when UMAMI_WEBSITE_ID is unset")
	}
	if rec.Header().Get("Content-Security-Policy") != "" {
		t.Fatalf("CSP changed without UMAMI_WEBSITE_ID: %q", rec.Header().Get("Content-Security-Policy"))
	}

	req = httptest.NewRequest(http.MethodGet, "/cookies", nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if strings.Contains(rec.Body.String(), "Umami Cloud (EU region)") {
		t.Fatal("cookies page must not claim Umami Cloud when the website ID is unset")
	}
}

func TestUmamiScriptAndCSPWhenConfigured(t *testing.T) {
	cfg := Config{
		ProductName:    "Acme Go",
		CheckoutURL:    "https://checkout.example/pro",
		SupportEmail:   "help@acme.test",
		Domain:         "acme.test",
		HTTPAddr:       ":0",
		ProPriceEUR:    49,
		UmamiWebsiteID: testUmamiID,
	}
	srv := New(cfg, nil)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	wantScript := `<script defer src="https://cloud.umami.is/script.js" data-website-id="` + testUmamiID + `" data-do-not-track="true"></script>`
	if !strings.Contains(body, wantScript) {
		t.Fatal("landing missing Umami script with data-do-not-track")
	}
	csp := rec.Header().Get("Content-Security-Policy")
	for _, want := range []string{"https://cloud.umami.is", "https://gateway.umami.is", "script-src", "connect-src"} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP missing %q: %s", want, csp)
		}
	}

	for _, path := range []string{"/cookies", "/privacy"} {
		req = httptest.NewRequest(http.MethodGet, path, nil)
		rec = httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		page := rec.Body.String()
		for _, want := range []string{"Umami Cloud", "EU region", "no cookies", "aggregated statistics", "Global Privacy Control", "Do Not Track"} {
			if !strings.Contains(page, want) {
				t.Errorf("%s missing %q", path, want)
			}
		}
	}
}

func TestUmamiOmittedWhenGPCEnabled(t *testing.T) {
	cfg := Config{
		ProductName:    "Acme Go",
		SupportEmail:   "help@acme.test",
		Domain:         "acme.test",
		HTTPAddr:       ":0",
		ProPriceEUR:    49,
		UmamiWebsiteID: testUmamiID,
	}
	srv := New(cfg, nil)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Sec-GPC", "1")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "cloud.umami.is/script.js") {
		t.Fatal("Umami script must not render when Sec-GPC: 1")
	}
}
