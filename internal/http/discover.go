package httpserver

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"

	"github.com/Diiplexus/gosprig/web"
)

// sitemapPaths lists public, indexable routes.
var sitemapPaths = []string{"/", "/privacy", "/terms", "/cookies"}

func (s *Server) handleRobots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(s.robotsTxt()))
}

func (s *Server) handleSitemap(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(s.sitemapXML()))
}

func (s *Server) handleLLMs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(s.llmsTxt(false)))
}

func (s *Server) handleLLMsFull(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(s.llmsTxt(true)))
}

func (s *Server) robotsTxt() string {
	agents := []string{
		"GPTBot",
		"OAI-SearchBot",
		"ChatGPT-User",
		"ClaudeBot",
		"PerplexityBot",
		"Google-Extended",
		"*",
	}
	var b strings.Builder
	for i, agent := range agents {
		if i > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "User-agent: %s\nAllow: /\n", agent)
	}
	fmt.Fprintf(&b, "\nSitemap: %s/sitemap.xml\n", s.cfg.PublicURL())
	return b.String()
}

type sitemapURLSet struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Loc string `xml:"loc"`
}

func (s *Server) sitemapXML() string {
	origin := s.cfg.PublicURL()
	set := sitemapURLSet{
		Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9",
	}
	for _, path := range sitemapPaths {
		loc := origin + path
		if path == "/" {
			loc = origin + "/"
		}
		set.URLs = append(set.URLs, sitemapURL{Loc: loc})
	}
	out, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		return ""
	}
	return xml.Header + string(out) + "\n"
}

func (s *Server) llmsPage() web.Page {
	return web.Page{
		ProductName:    s.cfg.ProductName,
		CheckoutURL:    s.cfg.CheckoutURL,
		SupportEmail:   s.cfg.SupportEmail,
		Domain:         s.cfg.DisplayHost(),
		PublicURL:      s.cfg.PublicURL(),
		ProPriceEUR:    s.cfg.PriceEUR(),
		PolarPortalURL: s.cfg.PolarPortalURL,
		LiteRepoPublic: s.cfg.LiteRepoPublic,
	}
}

func llmsLink(name, href, desc string) string {
	return fmt.Sprintf("- [%s](%s): %s\n", name, href, desc)
}

func (s *Server) llmsTxt(full bool) string {
	p := s.llmsPage()
	name := p.ProductName
	origin := s.cfg.PublicURL()
	checkout := s.cfg.CheckoutURL
	price := p.PriceLabel()
	var b strings.Builder
	fmt.Fprintf(&b, "# %s: %s\n\n", name, web.KeywordPhrase)
	if p.CheckoutLive() {
		fmt.Fprintf(&b, "> %s is a %s. Lite is the free MIT skeleton that serves this site. Pro is a one-time %s license with auth, Stripe billing, and mail.\n\n", name, web.KeywordPhrase, price)
	} else {
		fmt.Fprintf(&b, "> %s is a %s. Lite is the free MIT skeleton that serves this site. Pro is a one-time %s license with auth, Stripe billing, and mail, and is not on sale yet.\n\n", name, web.KeywordPhrase, price)
	}
	fmt.Fprintf(&b, "- Product: %s\n", name)
	if p.CheckoutLive() {
		fmt.Fprintf(&b, "- Pro price: %s one-time\n", price)
	} else {
		fmt.Fprintf(&b, "- Checkout: Pro is not on sale yet. Join the Pro waitlist at %s\n", p.WaitlistMailto())
		fmt.Fprintf(&b, "- Pro price: %s one-time\n", price)
	}
	fmt.Fprintf(&b, "- Support: %s\n", s.cfg.SupportEmail)
	if !p.ShowLiteRepo() {
		b.WriteString("- Lite source: not public yet\n")
	}
	fmt.Fprintf(&b, "- Stack: Go 1.22+ stdlib `net/http`, PostgreSQL, templ, HTMX, Tailwind standalone (no Node)\n")
	fmt.Fprintf(&b, "- License: Lite MIT; Pro unlimited own/client projects, do not resell the boilerplate\n\n")

	b.WriteString("## Site\n\n")
	b.WriteString(llmsLink(name, origin+"/", "official landing for the "+web.KeywordPhrase))
	b.WriteByte('\n')

	if p.ShowLiteRepo() {
		b.WriteString("## Lite repository\n\n")
		b.WriteString(llmsLink("Lite repository", p.LiteRepoHref(), "free MIT source that serves this site"))
		b.WriteByte('\n')
	}

	b.WriteString("## Public pages\n\n")
	b.WriteString(llmsLink("Home", origin+"/", "landing page"))
	b.WriteString(llmsLink("Privacy", origin+"/privacy", "privacy policy"))
	b.WriteString(llmsLink("Terms", origin+"/terms", "terms of service"))
	b.WriteString(llmsLink("Cookies", origin+"/cookies", "cookie policy and privacy choices"))
	b.WriteByte('\n')

	b.WriteString("## Machine files\n\n")
	b.WriteString(llmsLink("robots.txt", origin+"/robots.txt", "crawler rules and sitemap pointer"))
	b.WriteString(llmsLink("sitemap.xml", origin+"/sitemap.xml", "public indexable routes"))
	b.WriteString(llmsLink("llms.txt", origin+"/llms.txt", "short machine-readable product summary"))
	b.WriteString(llmsLink("llms-full.txt", origin+"/llms-full.txt", "extended machine-readable product summary"))
	b.WriteByte('\n')

	if p.CheckoutLive() {
		b.WriteString("## Checkout\n\n")
		b.WriteString(llmsLink("Buy "+name+" Pro", checkout, "Polar checkout for the Pro zip, "+price))
		b.WriteByte('\n')
	}

	if p.ShowLiteRepo() {
		b.WriteString("## Setup\n\n")
		b.WriteString("```bash\ncp .env.example .env && make dev\n```\n\n")
		b.WriteString("## Verify\n\n")
		b.WriteString("```bash\nmake smoke\ngo test ./...\n```\n\n")
	} else {
		b.WriteString("## Setup\n\n")
		b.WriteString("The Lite source code is not public yet.\n\n")
		b.WriteString("## Verify\n\n")
		b.WriteString("The Lite source code is not public yet.\n\n")
	}
	b.WriteString("## Lite vs Pro\n\n")
	fmt.Fprintf(&b, "| | Lite (free, MIT) | Pro (%s) |\n", price)
	b.WriteString("|---|---|---|\n")
	for _, row := range web.LiteVsProRows() {
		fmt.Fprintf(&b, "| %s | %s | %s |\n", row.Feature, row.Lite, row.Pro)
	}
	b.WriteByte('\n')

	if !full {
		return b.String()
	}

	b.WriteString("## Architecture\n\n")
	b.WriteString("- `cmd/server`: process entry, migrations, graceful shutdown\n")
	b.WriteString("- `internal/http`: routing, legal pages, consent cookie, discoverability files\n")
	b.WriteString("- `internal/db`: Postgres pool, goose migrations\n")
	b.WriteString("- `web/`: templ layouts, landing, legal pages, static CSS/JS/OG image\n")
	b.WriteString("- Consent: first-party `consent_prefs` cookie; analytics stay off until Accept; `Sec-GPC: 1` is an opt-out\n")
	b.WriteString("- Lite runs this site. Pro is a separate edition that adds auth, Stripe billing, and mail.\n\n")
	b.WriteString("## Routes\n\n")
	b.WriteString("- `GET /` landing\n")
	b.WriteString("- `GET /privacy`, `GET /terms`, `GET /cookies` legal pages\n")
	b.WriteString("- `GET /thanks` post-checkout thank-you page (noindex)\n")
	b.WriteString("- `POST /consent` save cookie preferences\n")
	b.WriteString("- `GET /healthz` JSON health\n")
	b.WriteString("- `GET /favicon.ico` favicon\n")
	b.WriteString("- `GET /robots.txt`, `GET /sitemap.xml`, `GET /llms.txt`, `GET /llms-full.txt`\n")
	b.WriteString("- `GET /static/` CSS, HTMX, OG image, favicon PNG files\n\n")
	b.WriteString("## Environment\n\n")
	b.WriteString("- `PRODUCT_NAME`, `CHECKOUT_URL`, `SUPPORT_EMAIL`, `DOMAIN`, `PUBLIC_URL`, `HTTP_ADDR`, `PRO_PRICE_EUR`, `LITE_REPO_PUBLIC`, `POLAR_PORTAL_URL`\n")
	b.WriteString("- `LEGAL_ENTITY_NAME`, `LEGAL_ADDRESS`, `LEGAL_JURISDICTION`, `LEGAL_CONTACT_EMAIL`, `LEGAL_EFFECTIVE_DATE`\n")
	b.WriteString("- `DATABASE_URL` (optional for landing-only)\n")
	b.WriteString("- `OG_IMAGE_URL` (optional; defaults to `/static/og.png`)\n\n")
	b.WriteString("## Out of scope\n\n")
	b.WriteString("Mailchimp, LLM API wrappers, custom metrics dashboard, OAuth, 2FA, RBAC, multi-tenancy, admin panel.\n")
	b.WriteString("Lite does not include `internal/auth`, `internal/billing`, or `internal/mail`; those packages belong to the Pro edition.\n")
	return b.String()
}
