package httpserver

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Diiplexus/gosprig/web"
)

func TestThanksPage(t *testing.T) {
	cfg := Config{
		ProductName:    "Acme Go",
		CheckoutURL:    "https://checkout.example/pro",
		SupportEmail:   "help@acme.test",
		Domain:         "acme.test",
		HTTPAddr:       ":0",
		ProPriceEUR:    49,
		PolarPortalURL: "https://polar.sh/gosprig/portal",
	}
	srv := New(cfg, nil)

	req := httptest.NewRequest(http.MethodGet, "/thanks?checkout_id=chk_secret_123", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"Thanks for buying Acme Go Pro",
		"Check your email for the Polar receipt and download access.",
		"https://polar.sh/gosprig/portal",
		"Polar customer portal",
		"Customer portal",
		"Unzip the Pro archive.",
		"cp .env.example .env",
		"make dev",
		"needs Docker, or an existing Postgres",
		"DATABASE_URL",
		"See the README inside the zip",
		"help@acme.test",
		`name="robots" content="noindex"`,
		`href="/" class="flex items-center gap-2 font-semibold tracking-tight"`,
		`>Back to home</a>`,
		`<header class="sticky top-0`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("/thanks missing %q", want)
		}
	}
	if strings.Contains(body, "Thanks for buying Acme Go Pro. Check your email") {
		t.Fatal("/thanks repeats the thank-you sentence after the heading")
	}
	if strings.Contains(body, "Join the Pro waitlist") {
		t.Fatal("/thanks must not show the waitlist CTA")
	}
	if strings.Contains(body, "Buy Acme Go Pro") {
		t.Fatal("/thanks must not show the buy CTA")
	}
	if strings.Contains(body, `data-umami-event="buy-pro-click"`) || strings.Contains(body, `data-umami-event="waitlist-click"`) {
		t.Fatal("/thanks must not attach a sales click event; a pageview is enough")
	}
	if strings.Contains(body, "chk_secret_123") || strings.Contains(body, "checkout_id") {
		t.Fatal("/thanks must not echo checkout_id")
	}
	if strings.Contains(body, `rel="canonical"`) {
		t.Fatal("/thanks must omit canonical")
	}

	req = httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if strings.Contains(rec.Body.String(), "/thanks") {
		t.Fatal("sitemap must not include /thanks")
	}
}

func TestThanksUsesDefaultPortalWhenUnset(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/thanks", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), web.DefaultPolarPortal) {
		t.Fatal("/thanks missing default Polar portal URL")
	}
}

func TestThanksWaitlistHeaderUsesPortal(t *testing.T) {
	srv := waitlistServer(t)
	req := httptest.NewRequest(http.MethodGet, "/thanks", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if strings.Contains(body, "Join the Pro waitlist") {
		t.Fatal("/thanks must hide the waitlist CTA")
	}
	if !strings.Contains(body, "Customer portal") {
		t.Fatal("/thanks header missing Customer portal")
	}
	if !strings.Contains(body, "Check your email for the Polar receipt and download access.") {
		t.Fatal("/thanks first paragraph should start with the email check")
	}
	if strings.Contains(body, "Thanks for buying Acme Go Pro. Check your email") {
		t.Fatal("/thanks repeats the thank-you sentence after the heading")
	}
}

func TestLLMsMarkdownLinks(t *testing.T) {
	mdLink := regexp.MustCompile(`\[[^\]]+\]\(https?://[^)]+\)`)

	private := testServer(t)
	for _, path := range []string{"/llms.txt", "/llms-full.txt"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		private.Handler().ServeHTTP(rec, req)
		body := rec.Body.String()
		if !mdLink.MatchString(body) {
			t.Fatalf("%s missing Markdown links", path)
		}
		if strings.Contains(body, "https://github.com/Diiplexus/gosprig") {
			t.Fatalf("%s must not link the Lite repository while LITE_REPO_PUBLIC is false", path)
		}
		for _, want := range []string{
			"[Home](https://acme.test/)",
			"[Privacy](https://acme.test/privacy)",
			"[Terms](https://acme.test/terms)",
			"[Cookies](https://acme.test/cookies)",
			"[robots.txt](https://acme.test/robots.txt)",
			"[sitemap.xml](https://acme.test/sitemap.xml)",
			"[llms.txt](https://acme.test/llms.txt)",
			"[llms-full.txt](https://acme.test/llms-full.txt)",
			"[Buy Acme Go Pro](https://checkout.example/pro)",
		} {
			if !strings.Contains(body, want) {
				t.Errorf("%s missing %q", path, want)
			}
		}
	}

	publicCfg := Config{
		ProductName:    "Acme Go",
		CheckoutURL:    "",
		SupportEmail:   "help@acme.test",
		Domain:         "acme.test",
		HTTPAddr:       ":0",
		ProPriceEUR:    49,
		LiteRepoPublic: true,
	}
	public := New(publicCfg, nil)
	req := httptest.NewRequest(http.MethodGet, "/llms.txt", nil)
	rec := httptest.NewRecorder()
	public.Handler().ServeHTTP(rec, req)
	body := rec.Body.String()
	if !strings.Contains(body, "[Lite repository](https://github.com/Diiplexus/gosprig)") {
		t.Fatal("public llms.txt missing Lite repository Markdown link")
	}
	if strings.Contains(body, "## Checkout") {
		t.Fatal("waitlist llms.txt must omit the checkout section")
	}
}

func TestReadmeLiteVsProTableMatchesLLMs(t *testing.T) {
	root := repoRoot(t)
	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	readmeRows := markdownTableRows(string(readme), "## Lite vs Pro")
	if len(readmeRows) == 0 {
		t.Fatal("README missing Lite vs Pro table rows")
	}

	cfg := Config{
		ProductName:  "gosprig",
		SupportEmail: "hello@gosprig.dev",
		Domain:       "acme.test",
		HTTPAddr:     ":0",
		ProPriceEUR:  49,
	}
	srv := New(cfg, nil)
	req := httptest.NewRequest(http.MethodGet, "/llms.txt", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	llmsRows := markdownTableRows(rec.Body.String(), "## Lite vs Pro")
	if len(llmsRows) == 0 {
		t.Fatal("llms.txt missing Lite vs Pro table rows")
	}
	if strings.Join(readmeRows, "\n") != strings.Join(llmsRows, "\n") {
		t.Fatalf("README and llms.txt Lite vs Pro tables differ\nREADME:\n%s\nllms:\n%s", strings.Join(readmeRows, "\n"), strings.Join(llmsRows, "\n"))
	}
	if !strings.Contains(string(readme), "€49 + VAT") {
		t.Fatal("README Lite vs Pro table must show €49 + VAT")
	}
	if !strings.Contains(rec.Body.String(), "€49 + VAT") {
		t.Fatal("llms.txt Lite vs Pro table must show €49 + VAT")
	}
}

func markdownTableRows(body, heading string) []string {
	idx := strings.Index(body, heading)
	if idx < 0 {
		return nil
	}
	rest := body[idx+len(heading):]
	var rows []string
	seenHeader := false
	for _, line := range strings.Split(rest, "\n") {
		trim := strings.TrimSpace(line)
		if trim == "" {
			if seenHeader && len(rows) > 0 {
				break
			}
			continue
		}
		if !strings.HasPrefix(trim, "|") {
			if seenHeader {
				break
			}
			continue
		}
		if strings.Contains(trim, "---") {
			seenHeader = true
			continue
		}
		if !seenHeader {
			continue
		}
		rows = append(rows, trim)
	}
	return rows
}
