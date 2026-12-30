package httpserver

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func legalTestServer(t *testing.T) *Server {
	t.Helper()
	cfg := Config{
		ProductName:        "Acme Go",
		CheckoutURL:        "https://checkout.example/pro",
		SupportEmail:       "help@acme.test",
		Domain:             "acme.test",
		HTTPAddr:           ":0",
		LegalEntityName:    "Acme Legal SRL",
		LegalAddress:       "Via Roma 1, Milan",
		LegalJurisdiction:  "Italy (EU)",
		LegalContactEmail:  "privacy@acme.test",
		LegalEffectiveDate: "2026-03-15",
		ProPriceEUR:        49,
	}
	return New(cfg, nil)
}

func TestLegalPagesRenderEnvMetadata(t *testing.T) {
	srv := legalTestServer(t)
	cases := []struct {
		path string
		want []string
	}{
		{"/privacy", []string{"Acme Legal SRL", "Via Roma 1, Milan", "privacy@acme.test", "2026-03-15", "GDPR", "CCPA", "We do not sell or share personal information", "Sec-GPC", "supervisory authority"}},
		{"/terms", []string{"Acme Legal SRL", "Italy (EU)", "privacy@acme.test", "2026-03-15", "Limitation of liability", "Lite source code is governed by its MIT license."}},
		{"/cookies", []string{"Acme Legal SRL", "consent_prefs", "Strictly necessary", "Optional analytics", "Save preferences", "2026-03-15"}},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d", tc.path, rec.Code)
		}
		body := rec.Body.String()
		for _, want := range tc.want {
			if !strings.Contains(body, want) {
				t.Errorf("%s missing %q", tc.path, want)
			}
		}
		if strings.Contains(body, "internal/auth") {
			t.Errorf("%s leaked Pro package path", tc.path)
		}
		if strings.Contains(body, "customizable starting template") {
			t.Errorf("%s still renders the legal template notice", tc.path)
		}
		if !strings.Contains(body, `rel="icon" href="/favicon.ico"`) {
			t.Errorf("%s missing favicon link", tc.path)
		}
		assertSiteNav(t, tc.path, body)
	}
}

func TestLegalPagesRewriteFragmentCheckoutURL(t *testing.T) {
	cfg := Config{
		ProductName:        "Acme Go",
		CheckoutURL:        "#pricing",
		SupportEmail:       "help@acme.test",
		Domain:             "acme.test",
		HTTPAddr:           ":0",
		LegalEntityName:    "Acme Legal SRL",
		LegalAddress:       "Via Roma 1, Milan",
		LegalJurisdiction:  "Italy (EU)",
		LegalContactEmail:  "privacy@acme.test",
		LegalEffectiveDate: "2026-03-15",
	}
	srv := New(cfg, nil)
	req := httptest.NewRequest(http.MethodGet, "/cookies", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `href="/#pricing"`) {
		t.Fatal("legal page should rewrite fragment checkout URLs to /#pricing")
	}
	if strings.Contains(body, `href="#pricing"`) {
		t.Fatal("legal page still has a same-page #pricing checkout link")
	}
}

func TestLegalPagesIncludeSiteNav(t *testing.T) {
	srv := legalTestServer(t)
	for _, path := range []string{"/cookies", "/privacy", "/terms"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200", path, rec.Code)
		}
		assertSiteNav(t, path, rec.Body.String())
	}
}

func assertSiteNav(t *testing.T, path, body string) {
	t.Helper()
	for _, want := range []string{
		`<header class="sticky top-0`,
		`href="/" class="flex items-center gap-2 font-semibold tracking-tight"`,
		`aria-label="Site"`,
		`href="/#problem"`,
		`href="/#compare"`,
		`href="/#pricing"`,
		`href="/#faq"`,
		`href="https://checkout.example/pro"`,
		`>Back to home</a>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("%s missing navigation %q", path, want)
		}
	}
}

func TestConsentAcceptAndRejectPersist(t *testing.T) {
	srv := legalTestServer(t)

	accept := postConsent(t, srv, url.Values{"action": {"accept"}, "redirect": {"/privacy"}}, nil)
	if accept.Code != http.StatusSeeOther {
		t.Fatalf("accept status = %d", accept.Code)
	}
	cookie := consentCookie(t, accept)
	if cookie.Path != "/" || cookie.SameSite != http.SameSiteLaxMode || !cookie.HttpOnly {
		t.Fatalf("cookie attrs = %#v", cookie)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(cookie)
	if !AnalyticsAllowed(req) {
		t.Fatal("expected analytics allowed after accept")
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if strings.Contains(rec.Body.String(), "Cookies and privacy choices") {
		t.Fatal("banner still shown after accept")
	}
	if !strings.Contains(rec.Body.String(), `data-analytics-allowed="true"`) {
		t.Fatal("landing missing analytics allowed flag")
	}

	reject := postConsent(t, srv, url.Values{"action": {"reject"}, "redirect": {"/"}}, nil)
	cookie = consentCookie(t, reject)
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(cookie)
	if AnalyticsAllowed(req) {
		t.Fatal("expected analytics blocked after reject")
	}
}

func TestConsentHTMXRedirect(t *testing.T) {
	srv := legalTestServer(t)
	form := url.Values{"action": {"accept"}, "redirect": {"/cookies"}}
	req := httptest.NewRequest(http.MethodPost, "/consent", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("HX-Request", "true")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d", rec.Code)
	}
	if rec.Header().Get("HX-Redirect") != "/cookies" {
		t.Fatalf("HX-Redirect = %q", rec.Header().Get("HX-Redirect"))
	}
}

func TestGPCBlocksAnalytics(t *testing.T) {
	srv := legalTestServer(t)
	accept := postConsent(t, srv, url.Values{"action": {"accept"}, "redirect": {"/"}}, nil)
	cookie := consentCookie(t, accept)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(cookie)
	req.Header.Set("Sec-GPC", "1")
	if AnalyticsAllowed(req) {
		t.Fatal("Sec-GPC: 1 must block analytics even after accept")
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	body := rec.Body.String()
	if !strings.Contains(body, `data-analytics-allowed="false"`) {
		t.Fatal("expected analytics flag false under GPC")
	}

	req = httptest.NewRequest(http.MethodGet, "/cookies", nil)
	req.Header.Set("Sec-GPC", "1")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), "Global Privacy Control") {
		t.Fatal("cookie page should expose GPC status")
	}

	gpcAccept := postConsent(t, srv, url.Values{"action": {"accept"}, "redirect": {"/"}}, map[string]string{"Sec-GPC": "1"})
	cookie = consentCookie(t, gpcAccept)
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(cookie)
	prefs, ok := ReadConsentPrefs(req)
	if !ok || prefs.Analytics {
		t.Fatalf("GPC accept should persist analytics=false, got %#v ok=%v", prefs, ok)
	}
}

func TestConsentRejectsOpenRedirect(t *testing.T) {
	srv := legalTestServer(t)
	rec := postConsent(t, srv, url.Values{"action": {"reject"}, "redirect": {"https://evil.example"}}, nil)
	if rec.Header().Get("Location") != "/" {
		t.Fatalf("Location = %q", rec.Header().Get("Location"))
	}
}

func TestConsentKeepsCookiePreferencesHash(t *testing.T) {
	srv := legalTestServer(t)
	rec := postConsent(t, srv, url.Values{"action": {"save"}, "redirect": {"/cookies?saved=1#preferences"}}, nil)
	if rec.Header().Get("Location") != "/cookies?saved=1#preferences" {
		t.Fatalf("Location = %q", rec.Header().Get("Location"))
	}
}

func postConsent(t *testing.T, srv *Server, form url.Values, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/consent", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func consentCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == consentCookieName {
			return c
		}
	}
	t.Fatal("missing consent_prefs cookie")
	return nil
}
