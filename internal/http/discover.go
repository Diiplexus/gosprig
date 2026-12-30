package httpserver

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"

	"github.com/Diiplexus/gosprig/web"
)

// sitemapPaths lists public, indexable routes. Pro adds /pricing after rebase.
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
		LiteRepoPublic: s.cfg.LiteRepoPublic,
	}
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
		fmt.Fprintf(&b, "> %s is a %s. Lite is the free MIT skeleton that serves this site. Pro is planned as a one-time %s license with auth, Stripe billing, and mail, and is not on sale yet.\n\n", name, web.KeywordPhrase, price)
	}
	fmt.Fprintf(&b, "- Product: %s\n", name)
	fmt.Fprintf(&b, "- Public URL: %s\n", origin)
	if p.CheckoutLive() {
		fmt.Fprintf(&b, "- Checkout URL: %s\n", checkout)
		fmt.Fprintf(&b, "- Pro price: %s one-time\n", price)
	} else {
		fmt.Fprintf(&b, "- Checkout: Pro is not on sale yet. Join the Pro waitlist at %s\n", p.WaitlistMailto())
		fmt.Fprintf(&b, "- Pro price: %s one-time planned launch price\n", price)
	}
	fmt.Fprintf(&b, "- Support: %s\n", s.cfg.SupportEmail)
	if p.ShowLiteRepo() {
		fmt.Fprintf(&b, "- Lite repository: %s\n", p.LiteRepoHref())
	} else {
		b.WriteString("- Lite source: not public yet\n")
	}
	fmt.Fprintf(&b, "- Stack: Go 1.22+ stdlib `net/http`, PostgreSQL, templ, HTMX, Tailwind standalone (no Node)\n")
	fmt.Fprintf(&b, "- License: Lite MIT; Pro unlimited own/client projects, do not resell the boilerplate\n\n")
	if p.ShowLiteRepo() {
		b.WriteString("## Setup\n\n")
		b.WriteString("```bash\ncp .env.example .env && make dev\n```\n\n")
		b.WriteString("## Verify\n\n")
		b.WriteString("```bash\nmake smoke\ngo test ./...\n```\n\n")
	} else {
		b.WriteString("## Setup\n\n")
		b.WriteString("The Lite source code is not public yet.\n\n")
	}
	b.WriteString("## Lite vs Pro\n\n")
	fmt.Fprintf(&b, "| | Lite (free, MIT) | Pro (%s one-time) |\n", price)
	b.WriteString("|---|---|---|\n")
	fmt.Fprintf(&b, "| Screens | %s | Landing, login/signup, pricing, `/app`, account/billing |\n", web.LiteScreens)
	b.WriteString("| Go stdlib net/http, templ/HTMX, Tailwind standalone, Postgres | yes | yes |\n")
	b.WriteString("| Auth, sessions, Stripe Checkout/webhooks/portal, Mailer/Resend | no | yes |\n")
	b.WriteString("| Optional Plausible/Umami | no | yes, gated by cookie consent |\n")
	b.WriteString("| Lifetime updates | no | yes |\n\n")
	fmt.Fprintf(&b, "Public pages: %s/ %s/privacy %s/terms %s/cookies\n", origin, origin, origin, origin)
	fmt.Fprintf(&b, "Machine files: %s/robots.txt %s/sitemap.xml %s/llms.txt %s/llms-full.txt\n", origin, origin, origin, origin)

	if !full {
		return b.String()
	}

	b.WriteString("\n## Architecture\n\n")
	b.WriteString("- `cmd/server`: process entry, migrations, graceful shutdown\n")
	b.WriteString("- `internal/http`: routing, legal pages, consent cookie, discoverability files\n")
	b.WriteString("- `internal/db`: Postgres pool, goose migrations\n")
	b.WriteString("- `web/`: templ layouts, landing, legal pages, static CSS/JS/OG image\n")
	b.WriteString("- Consent: first-party `consent_prefs` cookie; analytics stay off until Accept; `Sec-GPC: 1` is an opt-out\n")
	b.WriteString("- Lite runs this site. Pro is a separate edition that adds auth, Stripe billing, and mail.\n\n")
	b.WriteString("## Routes\n\n")
	b.WriteString("- `GET /` landing\n")
	b.WriteString("- `GET /privacy`, `GET /terms`, `GET /cookies` legal pages\n")
	b.WriteString("- `POST /consent` save cookie preferences\n")
	b.WriteString("- `GET /healthz` JSON health\n")
	b.WriteString("- `GET /favicon.ico` favicon\n")
	b.WriteString("- `GET /robots.txt`, `GET /sitemap.xml`, `GET /llms.txt`, `GET /llms-full.txt`\n")
	b.WriteString("- `GET /static/` CSS, HTMX, OG image, favicon PNG files\n\n")
	b.WriteString("## Environment\n\n")
	b.WriteString("- `PRODUCT_NAME`, `CHECKOUT_URL`, `SUPPORT_EMAIL`, `DOMAIN`, `PUBLIC_URL`, `HTTP_ADDR`, `PRO_PRICE_EUR`, `LITE_REPO_PUBLIC`\n")
	b.WriteString("- `LEGAL_ENTITY_NAME`, `LEGAL_ADDRESS`, `LEGAL_JURISDICTION`, `LEGAL_CONTACT_EMAIL`, `LEGAL_EFFECTIVE_DATE`\n")
	b.WriteString("- `DATABASE_URL` (optional for landing-only)\n")
	b.WriteString("- `OG_IMAGE_URL` (optional; defaults to `/static/og.png`)\n\n")
	b.WriteString("## Out of scope\n\n")
	b.WriteString("Mailchimp, LLM API wrappers, custom metrics dashboard, OAuth, 2FA, RBAC, multi-tenancy, admin panel.\n")
	b.WriteString("Lite does not include `internal/auth`, `internal/billing`, or `internal/mail`; those packages belong to the Pro edition.\n")
	return b.String()
}
