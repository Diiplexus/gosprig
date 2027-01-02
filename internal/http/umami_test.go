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
	if !strings.Contains(body, `name="htmx-config" content="{&#34;includeIndicatorStyles&#34;:false}"`) && !strings.Contains(body, `name="htmx-config" content='{"includeIndicatorStyles":false}'`) {
		t.Fatal("layout must disable HTMX injected indicator styles")
	}
	if !strings.Contains(body, "Optional analytics stay off unless you allow them.") {
		t.Fatal("kit banner must keep the consent-gated analytics sentence when Umami is unset")
	}
	if strings.Contains(body, "Cookieless, aggregated statistics (Umami)") {
		t.Fatal("kit banner must not mention Umami when UMAMI_WEBSITE_ID is unset")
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
	for _, want := range []string{
		"The site sets no analytics cookies.",
		"Cookieless, aggregated statistics (Umami) run unless Global Privacy Control or Do Not Track is on.",
		"This choice covers optional cookies.",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("Umami banner missing %q", want)
		}
	}
	if strings.Contains(body, "Optional analytics stay off unless you allow them.") {
		t.Fatal("Umami banner must not say optional analytics stay off until allowed")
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
		if strings.Contains(page, "Optional analytics stay off unless you allow them.") {
			t.Errorf("%s still says optional analytics stay off until allowed", path)
		}
	}

	req = httptest.NewRequest(http.MethodGet, "/cookies", nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	cookies := rec.Body.String()
	if !strings.Contains(cookies, "This choice covers optional cookies.") {
		t.Fatal("/cookies preferences must say the banner choice covers optional cookies")
	}
	if strings.Contains(cookies, "Off unless you enable it.") {
		t.Fatal("/cookies must not say analytics stay off unless enabled when Umami is on")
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
