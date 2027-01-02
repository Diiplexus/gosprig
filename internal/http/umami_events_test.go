package httpserver

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUmamiWaitlistClickEvents(t *testing.T) {
	srv := waitlistServer(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	body := rec.Body.String()
	if strings.Count(body, `data-umami-event="waitlist-click"`) < 4 {
		t.Fatalf("waitlist landing missing waitlist-click events, got %d", strings.Count(body, `data-umami-event="waitlist-click"`))
	}
	for _, loc := range []string{"header", "hero", "pricing", "final"} {
		want := `data-umami-event="waitlist-click" data-umami-event-location="` + loc + `"`
		if !strings.Contains(body, want) {
			t.Errorf("waitlist landing missing %s", want)
		}
	}
	if strings.Contains(body, `data-umami-event="buy-pro-click"`) {
		t.Fatal("waitlist landing must not emit buy-pro-click")
	}
}

func TestUmamiBuyClickEventsWhenCheckoutLive(t *testing.T) {
	srv := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	body := rec.Body.String()
	if strings.Count(body, `data-umami-event="buy-pro-click"`) < 4 {
		t.Fatalf("checkout landing missing buy-pro-click events, got %d", strings.Count(body, `data-umami-event="buy-pro-click"`))
	}
	for _, loc := range []string{"header", "hero", "pricing", "final"} {
		want := `data-umami-event="buy-pro-click" data-umami-event-location="` + loc + `"`
		if !strings.Contains(body, want) {
			t.Errorf("checkout landing missing %s", want)
		}
	}
	if strings.Contains(body, `data-umami-event="waitlist-click"`) {
		t.Fatal("checkout landing must not emit waitlist-click")
	}

	req = httptest.NewRequest(http.MethodGet, "/privacy", nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `data-umami-event="buy-pro-click" data-umami-event-location="header"`) {
		t.Fatal("legal header missing buy-pro-click")
	}
}

func TestUmamiGitHubLiteClickEvents(t *testing.T) {
	cfg := Config{
		ProductName:    "Acme Go",
		CheckoutURL:    "",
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
	if strings.Count(body, `data-umami-event="github-lite-click"`) < 5 {
		t.Fatalf("public landing missing github-lite-click events, got %d", strings.Count(body, `data-umami-event="github-lite-click"`))
	}
	for _, loc := range []string{"header", "header-menu", "hero-badge", "hero", "hero-source", "final"} {
		want := `data-umami-event="github-lite-click" data-umami-event-location="` + loc + `"`
		if !strings.Contains(body, want) {
			t.Errorf("public landing missing %s", want)
		}
	}
}
