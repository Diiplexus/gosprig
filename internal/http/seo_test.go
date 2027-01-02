package httpserver

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLiteRepoPublicModesAcrossSurfaces(t *testing.T) {
	repo := "https://github.com/Diiplexus/gosprig"
	cases := []struct {
		name         string
		litePublic   bool
		checkout     string
		wantLanding  []string
		denyLanding  []string
		wantJSONLite bool
		wantJSONPro  bool
		wantSameAs   bool
		wantLLMsRepo bool
		wantSetup    bool
		wantFAQYes   bool
	}{
		{
			name:         "private repo waitlist",
			litePublic:   false,
			checkout:     "",
			wantLanding:  []string{"The Lite source code is not public yet.", "No. The Lite source code is not public yet.", "one-time €49 + VAT license and is not on sale yet"},
			denyLanding:  []string{repo, "Clone Lite", "git clone", "GitHub Issues", "Yes — Lite", `"name":"Lite"`, `"price":"0"`},
			wantJSONLite: false,
			wantJSONPro:  false,
			wantSameAs:   false,
			wantLLMsRepo: false,
			wantSetup:    false,
			wantFAQYes:   false,
		},
		{
			name:         "private repo checkout live",
			litePublic:   false,
			checkout:     "https://checkout.example/pro",
			wantLanding:  []string{"The Lite source code is not public yet.", "Pro is a one-time €49 + VAT license", "Buy Acme Go Pro, €49 + VAT"},
			denyLanding:  []string{repo, "Clone Lite", "git clone", `"name":"Lite"`},
			wantJSONLite: false,
			wantJSONPro:  true,
			wantSameAs:   false,
			wantLLMsRepo: false,
			wantSetup:    false,
			wantFAQYes:   false,
		},
		{
			name:         "public repo waitlist",
			litePublic:   true,
			checkout:     "",
			wantLanding:  []string{repo, "Clone the free Lite repo", "Yes — Lite is public at " + repo, `"name":"Lite"`, `"sameAs":["` + repo + `"]`},
			denyLanding:  []string{"The Lite source code is not public yet.", `"name":"Pro"`},
			wantJSONLite: true,
			wantJSONPro:  false,
			wantSameAs:   true,
			wantLLMsRepo: true,
			wantSetup:    true,
			wantFAQYes:   true,
		},
		{
			name:         "public repo checkout live",
			litePublic:   true,
			checkout:     "https://checkout.example/pro",
			wantLanding:  []string{repo, "Clone Lite", `"name":"Lite"`, `"name":"Pro"`, `"sameAs":["` + repo + `"]`},
			denyLanding:  []string{"The Lite source code is not public yet.", "Join the Pro waitlist"},
			wantJSONLite: true,
			wantJSONPro:  true,
			wantSameAs:   true,
			wantLLMsRepo: true,
			wantSetup:    true,
			wantFAQYes:   true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := Config{
				ProductName:    "Acme Go",
				CheckoutURL:    tc.checkout,
				SupportEmail:   "help@acme.test",
				Domain:         "acme.test",
				HTTPAddr:       ":0",
				ProPriceEUR:    49,
				LiteRepoPublic: tc.litePublic,
			}
			srv := New(cfg, nil)

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("landing status = %d", rec.Code)
			}
			body := rec.Body.String()
			for _, want := range tc.wantLanding {
				if !strings.Contains(body, want) {
					t.Errorf("landing missing %q", want)
				}
			}
			for _, deny := range tc.denyLanding {
				if strings.Contains(body, deny) {
					t.Errorf("landing should not contain %q", deny)
				}
			}
			if strings.Contains(body, "branch on top") || strings.Contains(body, "`pro` branch") {
				t.Fatal("landing still uses branch architecture copy")
			}
			if !strings.Contains(body, "Landing, legal pages (/privacy, /terms, /cookies), 404, and healthcheck") {
				t.Fatal("landing missing unified Lite screens description")
			}

			jsonLD := extractJSONLD(t, body)
			var payload map[string]any
			if err := json.Unmarshal([]byte(jsonLD), &payload); err != nil {
				t.Fatalf("JSON-LD parse: %v", err)
			}
			graph, _ := payload["@graph"].([]any)
			if len(graph) < 1 {
				t.Fatal("JSON-LD missing @graph")
			}
			app, _ := graph[0].(map[string]any)
			_, hasLite := findOffer(app, "Lite")
			_, hasPro := findOffer(app, "Pro")
			if hasLite != tc.wantJSONLite {
				t.Errorf("Lite offer present = %v, want %v", hasLite, tc.wantJSONLite)
			}
			if hasPro != tc.wantJSONPro {
				t.Errorf("Pro offer present = %v, want %v", hasPro, tc.wantJSONPro)
			}
			_, hasSameAs := app["sameAs"]
			if hasSameAs != tc.wantSameAs {
				t.Errorf("sameAs present = %v, want %v", hasSameAs, tc.wantSameAs)
			}

			faq, _ := graph[1].(map[string]any)
			faqRaw, _ := json.Marshal(faq)
			faqText := string(faqRaw)
			if tc.wantFAQYes {
				if !strings.Contains(faqText, "Yes — Lite is public at "+repo) {
					t.Fatal("FAQ JSON-LD should say the Lite code is public")
				}
			} else if !strings.Contains(faqText, "No. The Lite source code is not public yet.") {
				t.Fatal("FAQ JSON-LD should say the Lite code is not public yet")
			}

			for _, path := range []string{"/llms.txt", "/llms-full.txt"} {
				req = httptest.NewRequest(http.MethodGet, path, nil)
				rec = httptest.NewRecorder()
				srv.Handler().ServeHTTP(rec, req)
				llms := rec.Body.String()
				if tc.wantLLMsRepo {
					if !strings.Contains(llms, repo) {
						t.Errorf("%s missing repo URL", path)
					}
				} else if strings.Contains(llms, repo) {
					t.Errorf("%s leaked private repo URL", path)
				} else if !strings.Contains(llms, "Lite source: not public yet") {
					t.Errorf("%s missing private Lite source note", path)
				}
				if tc.wantSetup {
					if !strings.Contains(llms, "cp .env.example .env && make dev") {
						t.Errorf("%s missing setup commands", path)
					}
				} else if strings.Contains(llms, "cp .env.example .env && make dev") {
					t.Errorf("%s published setup commands while repo is private", path)
				}
				if !strings.Contains(llms, "Landing, legal pages (/privacy, /terms, /cookies), 404, and healthcheck") {
					t.Errorf("%s missing unified Lite screens description", path)
				}
				if strings.Contains(llms, "`pro` branch") || strings.Contains(llms, "pro branch") {
					t.Errorf("%s mentions the pro branch", path)
				}
			}
		})
	}
}

func TestCheckoutJSONLDDeclaresVATExcluded(t *testing.T) {
	cfg := Config{
		ProductName:  "Acme Go",
		CheckoutURL:  "https://checkout.example/pro",
		SupportEmail: "help@acme.test",
		Domain:       "acme.test",
		HTTPAddr:     ":0",
		ProPriceEUR:  49,
	}
	srv := New(cfg, nil)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"valueAddedTaxIncluded":false`) {
		t.Fatal("checkout JSON-LD missing valueAddedTaxIncluded=false")
	}
	jsonLD := extractJSONLD(t, body)
	var payload map[string]any
	if err := json.Unmarshal([]byte(jsonLD), &payload); err != nil {
		t.Fatalf("JSON-LD parse: %v", err)
	}
	graph, _ := payload["@graph"].([]any)
	app, _ := graph[0].(map[string]any)
	offer, ok := findOffer(app, "Pro")
	if !ok {
		t.Fatal("missing Pro offer")
	}
	spec, _ := offer["priceSpecification"].(map[string]any)
	if spec["@type"] != "UnitPriceSpecification" {
		t.Fatalf("priceSpecification type = %#v", spec["@type"])
	}
	if spec["price"] != "49" || spec["priceCurrency"] != "EUR" {
		t.Fatalf("priceSpecification = %#v", spec)
	}
	if spec["valueAddedTaxIncluded"] != false {
		t.Fatalf("valueAddedTaxIncluded = %#v, want false", spec["valueAddedTaxIncluded"])
	}
}

func extractJSONLD(t *testing.T, html string) string {
	t.Helper()
	const start = `<script type="application/ld+json">`
	i := strings.Index(html, start)
	if i < 0 {
		t.Fatal("missing JSON-LD script")
	}
	rest := html[i+len(start):]
	j := strings.Index(rest, "</script>")
	if j < 0 {
		t.Fatal("unterminated JSON-LD script")
	}
	return rest[:j]
}

func findOffer(app map[string]any, name string) (map[string]any, bool) {
	raw, ok := app["offers"]
	if !ok {
		return nil, false
	}
	offers, ok := raw.([]any)
	if !ok {
		return nil, false
	}
	for _, item := range offers {
		offer, _ := item.(map[string]any)
		if offer["name"] == name {
			return offer, true
		}
	}
	return nil, false
}

func TestCanonicalHostRedirects(t *testing.T) {
	cfg := Config{
		ProductName:  "Acme Go",
		SupportEmail: "help@acme.test",
		Domain:       "gosprig.dev",
		PublicOrigin: "https://gosprig.dev",
		HTTPAddr:     ":0",
		ProPriceEUR:  49,
	}
	srv := New(cfg, nil)

	req := httptest.NewRequest(http.MethodGet, "/privacy?saved=1", nil)
	req.Host = "gosprig.fly.dev"
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusMovedPermanently {
		t.Fatalf("status = %d, want 301", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "https://gosprig.dev/privacy?saved=1" {
		t.Fatalf("Location = %q", loc)
	}

	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Host = "www.gosprig.dev"
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusMovedPermanently {
		t.Fatalf("www status = %d, want 301", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "https://gosprig.dev/" {
		t.Fatalf("www Location = %q", loc)
	}

	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Host = "gosprig.dev"
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("canonical host status = %d, want 200", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Host = "gosprig.fly.dev"
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("healthz status = %d, want 200", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.URL.Path = "//evil.example/phish"
	req.Host = "gosprig.fly.dev"
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusMovedPermanently {
		t.Fatalf("open-redirect path status = %d, want 301", rec.Code)
	}
	loc := rec.Header().Get("Location")
	if !strings.HasPrefix(loc, "https://gosprig.dev/") {
		t.Fatalf("redirect left the canonical origin: %q", loc)
	}
	if strings.HasPrefix(loc, "https://gosprig.dev//") || strings.Contains(loc, "://evil") {
		t.Fatalf("unsafe Location = %q", loc)
	}

	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Host = "gosprig.fly.dev"
	req.Header.Set("X-Forwarded-Host", "evil.example")
	req.Header.Set("X-Forwarded-Proto", "https")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if loc := rec.Header().Get("Location"); loc != "https://gosprig.dev/" {
		t.Fatalf("redirect used a request header: %q", loc)
	}
}

func TestCanonicalRedirectDisabledForLocalAndUnsetPublicURL(t *testing.T) {
	cfg := Config{
		ProductName:  "Acme Go",
		SupportEmail: "help@acme.test",
		Domain:       "localhost:8080",
		HTTPAddr:     ":0",
	}
	srv := New(cfg, nil)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Host = "127.0.0.1:8080"
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("unset PUBLIC_URL status = %d, want 200", rec.Code)
	}

	cfg.PublicOrigin = "http://localhost:8080"
	srv = New(cfg, nil)
	req = httptest.NewRequest(http.MethodGet, "/privacy", nil)
	req.Host = "127.0.0.1:8080"
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("localhost PUBLIC_URL status = %d, want 200", rec.Code)
	}
}

func TestStaticListingCacheAndFavicon(t *testing.T) {
	srv := testServer(t)

	req := httptest.NewRequest(http.MethodGet, "/static/", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("/static/ status = %d, want 404", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/static/css/", nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("/static/css/ status = %d, want 404", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/favicon.ico", nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("favicon status = %d, want 200", rec.Code)
	}
	body, _ := io.ReadAll(rec.Body)
	if len(body) < 4 {
		t.Fatal("empty favicon")
	}
	if cc := rec.Header().Get("Cache-Control"); cc == "" {
		t.Fatal("favicon missing Cache-Control")
	}

	req = httptest.NewRequest(http.MethodGet, "/static/favicon-48.png", nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("favicon-48 status = %d, want 200", rec.Code)
	}
	if rec.Header().Get("Cache-Control") != "public, max-age=300, must-revalidate" {
		t.Fatalf("unversioned cache = %q", rec.Header().Get("Cache-Control"))
	}

	req = httptest.NewRequest(http.MethodGet, "/static/css/app.css?v="+srv.assetVer, nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("versioned css status = %d, want 200", rec.Code)
	}
	if rec.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Fatalf("versioned cache = %q", rec.Header().Get("Cache-Control"))
	}

	req = httptest.NewRequest(http.MethodGet, "/", nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	html := rec.Body.String()
	if !strings.Contains(html, `sizes="48x48"`) || !strings.Contains(html, "/static/favicon-48.png?v=") {
		t.Fatal("landing missing 48px PNG favicon link")
	}
	if !strings.Contains(html, "/static/css/app.css?v=") {
		t.Fatal("landing CSS URL is not versioned")
	}
}
