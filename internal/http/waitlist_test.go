package httpserver

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func waitlistServer(t *testing.T) *Server {
	t.Helper()
	cfg := Config{
		ProductName:  "Acme Go",
		CheckoutURL:  "",
		SupportEmail: "help@acme.test",
		Domain:       "acme.test",
		HTTPAddr:     ":0",
		ProPriceEUR:  59,
	}
	return New(cfg, nil)
}

func TestWaitlistModeLanding(t *testing.T) {
	srv := waitlistServer(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	mailto := "mailto:help@acme.test?subject=gosprig%20Pro%20waitlist"
	for _, want := range []string{
		"Join the Pro waitlist",
		mailto,
		"Pro is not on sale yet",
		"€59 is the planned launch price",
		"Can I buy Pro today?",
		"Lite is free and MIT. It runs this landing with Go stdlib, Postgres, templ, and HTMX.",
		"Pro will add auth, Stripe checkout, webhooks, and the customer portal.",
		"planned as a one-time €59 license and is not on sale yet",
		"The Lite source code is not public yet.",
		"No. The Lite source code is not public yet.",
		"Pro features",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("waitlist landing missing %q", want)
		}
	}
	for _, deny := range []string{
		"Get Pro",
		"Lemon Squeezy",
		"merchant of record",
		"full refund",
		"Delivery is automatic",
		"Delivery details are shown after payment",
		`"name":"Pro"`,
		"already wired",
		"charge your first customer",
		"Clone, set your env vars",
	} {
		if strings.Contains(body, deny) {
			t.Errorf("waitlist landing should not contain %q", deny)
		}
	}
	if strings.Count(body, "Join the Pro waitlist") < 4 {
		t.Fatalf("expected waitlist CTA in header, hero, pricing, and final section")
	}
	if strings.Contains(body, `"name":"Lite"`) || strings.Contains(body, `"price":"0"`) {
		t.Fatal("waitlist landing must drop the Lite offer while the repo is private")
	}
	if strings.Contains(body, `"name":"Pro"`) {
		t.Fatal("waitlist landing must not present a Pro offer")
	}
	if strings.Contains(body, "Pro is a one-time €59 license") {
		t.Fatal("waitlist description must use planned-price wording")
	}
}

func TestWaitlistModeLegalAndLLMs(t *testing.T) {
	srv := waitlistServer(t)
	mailto := "mailto:help@acme.test?subject=gosprig%20Pro%20waitlist"

	for _, path := range []string{"/privacy", "/terms", "/cookies"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d", path, rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, mailto) {
			t.Errorf("%s missing waitlist mailto", path)
		}
		if strings.Contains(body, "Get Pro") {
			t.Errorf("%s still shows Get Pro in waitlist mode", path)
		}
		if strings.Contains(body, "Lemon Squeezy") || strings.Contains(body, "merchant of record") {
			t.Errorf("%s names a checkout vendor", path)
		}
		if strings.Contains(body, "full refund") {
			t.Errorf("%s promises a refund while checkout is closed", path)
		}
	}

	for _, path := range []string{"/llms.txt", "/llms-full.txt"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		body := rec.Body.String()
		for _, want := range []string{"Pro is not on sale yet", mailto, "€59", "planned launch price", "planned as a one-time €59 license", "Lite source: not public yet"} {
			if !strings.Contains(body, want) {
				t.Errorf("%s missing %q", path, want)
			}
		}
		if strings.Contains(body, "Checkout URL:") {
			t.Errorf("%s still advertises a checkout URL in waitlist mode", path)
		}
		if strings.Contains(body, "Lemon Squeezy") || strings.Contains(body, "merchant of record") {
			t.Errorf("%s names a checkout vendor", path)
		}
	}
}

func TestCheckoutLiveModeCopy(t *testing.T) {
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
	body := rec.Body.String()
	for _, want := range []string{
		"Get Pro — €59 one-time",
		"Get Pro — €59",
		"https://checkout.example/pro",
		"Checkout is handled by the payment provider linked from the Get Pro button",
		"full refund",
		"How does Pro checkout work?",
		"Lite is free and MIT. It runs this landing with Go stdlib, Postgres, templ, and HTMX.",
		"Pro adds auth, Stripe checkout, webhooks, and the customer portal.",
		"Pro is a one-time €59 license",
		`"name":"Pro"`,
		`"price":"59"`,
		`"availability":"https://schema.org/InStock"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("live checkout landing missing %q", want)
		}
	}
	if strings.Contains(body, "Join the Pro waitlist") {
		t.Fatal("live checkout should restore Get Pro CTAs")
	}
	if strings.Contains(body, "Pro is not on sale yet") {
		t.Fatal("live checkout should not say Pro is not on sale")
	}
	if strings.Contains(body, "Lemon Squeezy") || strings.Contains(body, "merchant of record") {
		t.Fatal("live checkout copy must stay vendor-neutral")
	}
	if strings.Contains(body, "already wired") || strings.Contains(body, "charge your first customer") {
		t.Fatal("live checkout hero must not claim Lite already includes Pro plumbing")
	}
	if strings.Contains(body, "Pro will add auth") {
		t.Fatal("live checkout hero should describe Pro as available, not upcoming")
	}

	req = httptest.NewRequest(http.MethodGet, "/llms.txt", nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	llms := rec.Body.String()
	if !strings.Contains(llms, "Checkout URL: https://checkout.example/pro") {
		t.Fatal("llms.txt missing live checkout URL")
	}
	if strings.Contains(llms, "Lemon Squeezy") {
		t.Fatal("llms.txt names Lemon Squeezy")
	}
}

func TestRepoHasNoCheckoutVendorClaims(t *testing.T) {
	root := repoRoot(t)
	needles := []string{"Lemon Squeezy", "lemonsqueezy", "merchant of record"}
	skipDir := map[string]bool{".git": true, "bin": true, "tmp": true}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skipDir[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		name := d.Name()
		if name == "htmx.min.js" || strings.HasSuffix(name, "_templ.go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(name))
		switch ext {
		case ".go", ".templ", ".md", ".yml", ".yaml", ".sh", ".txt", ".example", ".toml":
		default:
			if name != "Makefile" && name != "Dockerfile" && name != ".env.example" {
				return nil
			}
		}
		body, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		rel, _ := filepath.Rel(root, path)
		lower := strings.ToLower(string(body))
		for _, needle := range needles {
			if strings.Contains(lower, strings.ToLower(needle)) {
				t.Errorf("%s still mentions %q", rel, needle)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
