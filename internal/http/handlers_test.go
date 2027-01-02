package httpserver

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/Diiplexus/gosprig/internal/db"
)

func testServer(t *testing.T) *Server {
	t.Helper()
	cfg := Config{
		ProductName:  "Acme Go",
		CheckoutURL:  "https://checkout.example/pro",
		SupportEmail: "help@acme.test",
		Domain:       "acme.test",
		HTTPAddr:     ":0",
		ProPriceEUR:  49,
	}
	return New(cfg, nil)
}

func TestLandingUsesEnvCopy(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"Acme Go",
		"Acme Go: Go SaaS starter kit (templ + HTMX)",
		"Acme Go: Go SaaS starter kit",
		"https://checkout.example/pro",
		"help@acme.test",
		"acme.test",
		"Buy Acme Go Pro, €49 + VAT",
		"Lite is free and MIT. It runs this landing with Go stdlib, Postgres, templ, and HTMX.",
		"The Lite source code is not public yet.",
		"Pro adds auth, Stripe checkout, webhooks, and the customer portal.",
		"One-time payment, zip with full source code, commercial license, VAT calculated at checkout by Polar.",
		"Lite and Pro",
		"Pro is a separate edition",
		"Pro features",
		"Stop rebuilding the same plumbing.",
		`rel="icon" href="/favicon.ico"`,
		"Privacy Policy",
		"Your Privacy Choices / Cookie Settings",
		"Accept all",
		"Reject non-essential",
		"Customize",
		`rel="canonical" href="https://acme.test/"`,
		`property="og:url" content="https://acme.test/"`,
		`property="og:site_name" content="Acme Go"`,
		`property="og:image" content="https://acme.test/static/og.png"`,
		`property="og:image:width" content="1200"`,
		`property="og:image:height" content="630"`,
		`property="og:image:type" content="image/png"`,
		`property="og:image:alt" content="Acme Go: Go SaaS starter kit"`,
		`name="twitter:card" content="summary_large_image"`,
		`"@type":["SoftwareApplication","Product"]`,
		`"@type":"FAQPage"`,
		`"price":"49"`,
		`<p id="consent-title"`,
		`<header class="sticky top-0`,
		`href="/" class="flex items-center gap-2 font-semibold tracking-tight"`,
		`href="#problem"`,
		`href="#pricing"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("landing missing %q", want)
		}
	}
	if strings.Contains(body, `<h2 id="consent-title"`) {
		t.Fatal("consent banner still uses a phantom h2")
	}
	if strings.Contains(body, "https://github.com/Diiplexus/gosprig") {
		t.Fatal("landing must hide the Lite repo URL while LITE_REPO_PUBLIC is false")
	}
	if strings.Contains(body, "Lemon Squeezy") || strings.Contains(body, "merchant of record") {
		t.Fatal("landing must not name a retired checkout vendor")
	}
	if strings.Contains(body, "€79") || strings.Contains(body, "full refund") || strings.Contains(body, "within 14 days") {
		t.Fatal("landing must not promise a future price or a refund period")
	}
	if !strings.Contains(body, `"availability":"https://schema.org/InStock"`) {
		t.Fatal("live checkout JSON-LD should mark the Pro offer InStock")
	}
	if strings.Contains(body, `"name":"Lite"`) || strings.Contains(body, `"price":"0"`) {
		t.Fatal("Lite offer must be omitted while LITE_REPO_PUBLIC is false")
	}
	if strings.Contains(body, "git clone") || strings.Contains(body, "Clone Lite free") {
		t.Fatal("landing must not imply Lite can be cloned while the repo is private")
	}
	if strings.Contains(body, "branch on top") || strings.Contains(body, "`pro` branch") {
		t.Fatal("landing must not describe Pro as a branch")
	}
	if strings.Contains(body, "customizable starting template") {
		t.Fatal("landing must not render the legal template notice")
	}
}

func TestNotFoundPage(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/does-not-exist", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "This page is not in the mux.") {
		t.Fatalf("expected styled 404 body, got %s", body)
	}
	if !strings.Contains(body, `name="robots" content="noindex"`) {
		t.Fatal("404 missing noindex")
	}
	if strings.Contains(body, `rel="canonical"`) {
		t.Fatal("404 must omit canonical")
	}
	if !strings.Contains(body, `href="/" class="flex items-center gap-2 font-semibold tracking-tight"`) {
		t.Fatal("404 missing brand home link")
	}
	if !strings.Contains(body, `href="/"`) || !strings.Contains(body, "Back to landing") {
		t.Fatal("404 missing a way back to /")
	}
}

func TestCanonicalURLs(t *testing.T) {
	srv := testServer(t)
	cases := []struct {
		path string
		want string
	}{
		{"/", `rel="canonical" href="https://acme.test/"`},
		{"/privacy", `rel="canonical" href="https://acme.test/privacy"`},
		{"/terms", `rel="canonical" href="https://acme.test/terms"`},
		{"/cookies", `rel="canonical" href="https://acme.test/cookies"`},
		{"/cookies?saved=1", `rel="canonical" href="https://acme.test/cookies"`},
		{"/privacy?consent=customize", `rel="canonical" href="https://acme.test/privacy"`},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200", tc.path, rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, tc.want) {
			t.Errorf("%s missing %s", tc.path, tc.want)
		}
		if strings.Contains(body, `rel="canonical" href="https://acme.test/"`) && tc.path != "/" {
			t.Errorf("%s canonicalized to /", tc.path)
		}
		ogWant := strings.Replace(tc.want, `rel="canonical" href=`, `property="og:url" content=`, 1)
		if !strings.Contains(body, ogWant) {
			t.Errorf("%s missing %s", tc.path, ogWant)
		}
	}
}

func TestDiscoverabilityFiles(t *testing.T) {
	srv := testServer(t)

	req := httptest.NewRequest(http.MethodGet, "/robots.txt", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("robots status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/plain; charset=utf-8" {
		t.Fatalf("robots content-type = %q", ct)
	}
	robots := rec.Body.String()
	for _, want := range []string{
		"User-agent: GPTBot",
		"User-agent: OAI-SearchBot",
		"User-agent: ChatGPT-User",
		"User-agent: ClaudeBot",
		"User-agent: PerplexityBot",
		"User-agent: Google-Extended",
		"User-agent: *",
		"Allow: /",
		"Sitemap: https://acme.test/sitemap.xml",
	} {
		if !strings.Contains(robots, want) {
			t.Errorf("robots.txt missing %q", want)
		}
	}

	req = httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("sitemap status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/xml; charset=utf-8" {
		t.Fatalf("sitemap content-type = %q", ct)
	}
	sitemap := rec.Body.String()
	for _, want := range []string{
		"https://acme.test/",
		"https://acme.test/privacy",
		"https://acme.test/terms",
		"https://acme.test/cookies",
	} {
		if !strings.Contains(sitemap, want) {
			t.Errorf("sitemap missing %q", want)
		}
	}
	for _, deny := range []string{"/app", "/account", "/login", "/signup", "/thanks"} {
		if strings.Contains(sitemap, "https://acme.test"+deny) {
			t.Errorf("sitemap should not include %s", deny)
		}
	}

	for _, path := range []string{"/llms.txt", "/llms-full.txt"} {
		req = httptest.NewRequest(http.MethodGet, path, nil)
		rec = httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d", path, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "text/plain; charset=utf-8" {
			t.Fatalf("%s content-type = %q", path, ct)
		}
		body := rec.Body.String()
		for _, want := range []string{"Acme Go", "Acme Go: Go SaaS starter kit", "https://acme.test", "[Buy Acme Go Pro](https://checkout.example/pro)", "€49 + VAT", "Lite vs Pro", "Lite source: not public yet", webLiteScreens(), "[Home](https://acme.test/)", "[robots.txt](https://acme.test/robots.txt)"} {
			if !strings.Contains(body, want) {
				t.Errorf("%s missing %q", path, want)
			}
		}
		if !strings.Contains(body, "](https://") && !strings.Contains(body, "](http://") {
			t.Errorf("%s missing Markdown links", path)
		}
		if strings.Contains(body, "cp .env.example .env && make dev") {
			t.Errorf("%s must not publish Lite setup commands while the repo is private", path)
		}
		if strings.Contains(body, "`pro` branch") || strings.Contains(body, "pro branch") {
			t.Errorf("%s still mentions the pro branch", path)
		}
	}
	req = httptest.NewRequest(http.MethodGet, "/llms-full.txt", nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	full := rec.Body.String()
	for _, want := range []string{"## Architecture", "## Routes", "## Environment", "## Out of scope", "internal/auth"} {
		if !strings.Contains(full, want) {
			t.Errorf("llms-full.txt missing %q", want)
		}
	}
}

func TestHealthzWithoutDB(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("content-type = %q", ct)
	}
	var payload map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["status"] != "ok" {
		t.Fatalf("payload = %#v", payload)
	}
}

func TestHealthzWithDB(t *testing.T) {
	dsn := os.Getenv("TEST_HTTP_DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://gosprig:gosprig@127.0.0.1:5432/gosprig_http_test?sslmode=disable"
	}
	sqlDB, err := db.Open(dsn)
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	defer sqlDB.Close()
	if err := db.Migrate(sqlDB); err != nil {
		t.Fatal(err)
	}

	cfg := LoadConfig()
	cfg.ProductName = "gosprig"
	srv := New(cfg, sqlDB)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/partials/status", nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("partial status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "healthz ok") {
		t.Fatalf("partial body = %s", rec.Body.String())
	}
}

func TestStaticCSS(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/static/css/app.css", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body, _ := io.ReadAll(rec.Body)
	if len(body) == 0 {
		t.Fatal("empty css")
	}
}

func TestLoadConfigDefaults(t *testing.T) {
	t.Setenv("PRODUCT_NAME", "")
	t.Setenv("CHECKOUT_URL", "")
	t.Setenv("SUPPORT_EMAIL", "")
	t.Setenv("DOMAIN", "")
	t.Setenv("PUBLIC_URL", "")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("PRO_PRICE_EUR", "")
	t.Setenv("POLAR_PORTAL_URL", "")
	t.Setenv("UMAMI_WEBSITE_ID", "")
	t.Setenv("LITE_REPO_PUBLIC", "")
	t.Setenv("LEGAL_ENTITY_NAME", "")
	t.Setenv("LEGAL_ADDRESS", "")
	t.Setenv("LEGAL_JURISDICTION", "")
	t.Setenv("LEGAL_CONTACT_EMAIL", "")
	t.Setenv("LEGAL_EFFECTIVE_DATE", "")
	t.Setenv("OG_IMAGE_URL", "")
	cfg := LoadConfig()
	if cfg.ProductName != "gosprig" {
		t.Fatalf("ProductName = %q", cfg.ProductName)
	}
	if cfg.CheckoutURL != "" {
		t.Fatalf("CheckoutURL = %q", cfg.CheckoutURL)
	}
	if cfg.CheckoutLive() {
		t.Fatal("CheckoutLive should be false when CHECKOUT_URL is unset")
	}
	if cfg.PublicURL() != "http://localhost:8080" {
		t.Fatalf("PublicURL = %q", cfg.PublicURL())
	}
	if cfg.LegalEntityName != "gosprig" {
		t.Fatalf("LegalEntityName = %q", cfg.LegalEntityName)
	}
	if cfg.LegalContactEmail != "hello@gosprig.dev" {
		t.Fatalf("LegalContactEmail fallback = %q", cfg.LegalContactEmail)
	}
	if cfg.LegalJurisdiction != "Italy (EU)" {
		t.Fatalf("LegalJurisdiction = %q", cfg.LegalJurisdiction)
	}
	if cfg.PriceEUR() != 49 {
		t.Fatalf("PriceEUR = %d", cfg.PriceEUR())
	}
	if cfg.LiteRepoPublic {
		t.Fatal("LITE_REPO_PUBLIC should default to false")
	}
	if cfg.PolarPortalURL != "https://polar.sh/gosprig/portal" {
		t.Fatalf("PolarPortalURL = %q", cfg.PolarPortalURL)
	}
	if cfg.UmamiWebsiteID != "" {
		t.Fatalf("UmamiWebsiteID = %q, want empty", cfg.UmamiWebsiteID)
	}
	if cfg.OGImageURL() != "http://localhost:8080/static/og.png" {
		t.Fatalf("OGImageURL = %q", cfg.OGImageURL())
	}

	t.Setenv("PUBLIC_URL", "https://gosprig.dev")
	t.Setenv("PRO_PRICE_EUR", "59")
	t.Setenv("LITE_REPO_PUBLIC", "true")
	cfg = LoadConfig()
	if cfg.PublicURL() != "https://gosprig.dev" {
		t.Fatalf("PUBLIC_URL override = %q", cfg.PublicURL())
	}
	if cfg.PriceEUR() != 59 {
		t.Fatalf("PRO_PRICE_EUR = %d", cfg.PriceEUR())
	}
	if !cfg.LiteRepoPublic {
		t.Fatal("LITE_REPO_PUBLIC=true should enable repo links")
	}
}

func TestProPriceIdenticalAcrossLandingJSONLDAndLLMs(t *testing.T) {
	cfg := Config{
		ProductName:  "Acme Go",
		CheckoutURL:  "https://checkout.example/pro",
		SupportEmail: "help@acme.test",
		Domain:       "acme.test",
		HTTPAddr:     ":0",
		ProPriceEUR:  59,
	}
	srv := New(cfg, nil)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("landing status = %d", rec.Code)
	}
	landing := rec.Body.String()

	req = httptest.NewRequest(http.MethodGet, "/llms.txt", nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	llms := rec.Body.String()

	req = httptest.NewRequest(http.MethodGet, "/llms-full.txt", nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	llmsFull := rec.Body.String()

	oldPrice := regexp.MustCompile(`€49([^0-9]|$)`)
	for _, body := range []string{landing, llms, llmsFull} {
		if !strings.Contains(body, "€59 + VAT") {
			t.Fatalf("expected configured price €59 + VAT in output, got snippet %q", clip(body, 240))
		}
		if oldPrice.MatchString(body) {
			t.Fatal("hardcoded €49 leaked after PRO_PRICE_EUR was set to 59")
		}
	}
	if !strings.Contains(landing, `"price":"59"`) {
		t.Fatal("JSON-LD offer price does not match configured Pro price")
	}
	if strings.Contains(landing, `"price":"49"`) {
		t.Fatal("JSON-LD still has hardcoded price 49")
	}
}

func TestLiteRepoLinksWhenPublic(t *testing.T) {
	cfg := Config{
		ProductName:    "Acme Go",
		CheckoutURL:    "https://checkout.example/pro",
		SupportEmail:   "help@acme.test",
		Domain:         "acme.test",
		HTTPAddr:       ":0",
		ProPriceEUR:    49,
		LiteRepoPublic: true,
	}
	srv := New(cfg, nil)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	body := rec.Body.String()
	repo := "https://github.com/Diiplexus/gosprig"
	for _, want := range []string{repo, "Clone the free Lite repo", `"codeRepository":"` + repo + `"`, `"sameAs":["` + repo + `"]`, `"name":"Lite"`, `"price":"0"`, "Yes — Lite is public at " + repo} {
		if !strings.Contains(body, want) {
			t.Errorf("public landing missing %q", want)
		}
	}
	if strings.Contains(body, "The Lite source code is not public yet.") {
		t.Fatal("public landing should not say the Lite source is private")
	}

	for _, path := range []string{"/llms.txt", "/llms-full.txt"} {
		req = httptest.NewRequest(http.MethodGet, path, nil)
		rec = httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		llms := rec.Body.String()
		if !strings.Contains(llms, repo) {
			t.Fatalf("%s missing Lite repository URL when public", path)
		}
		if !strings.Contains(llms, "cp .env.example .env && make dev") {
			t.Fatalf("%s missing Lite setup commands when the repo is public", path)
		}
	}
}

func webLiteScreens() string {
	return "Landing, legal pages (/privacy, /terms, /cookies), 404, and healthcheck"
}

func TestStaticOGImage(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/static/og.png", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "image/png") {
		t.Fatalf("content-type = %q", ct)
	}
	body, _ := io.ReadAll(rec.Body)
	if len(body) < 8 || string(body[:8]) != "\x89PNG\r\n\x1a\n" {
		t.Fatal("og.png is not a PNG")
	}
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
