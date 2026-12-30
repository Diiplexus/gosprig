package web

import (
	"fmt"
	"strings"
)

const (
	// LiteRepoURL is the Lite GitHub repository. Public links stay hidden until
	// LITE_REPO_PUBLIC is true so a private repo does not 404.
	LiteRepoURL = "https://github.com/Diiplexus/gosprig"

	DefaultOGImagePath = "/static/og.png"
	OGImageWidth       = 1200
	OGImageHeight      = 630
	OGImageType        = "image/png"
	DefaultProPriceEUR = 49
	KeywordPhrase      = "Go SaaS starter kit"

	// LiteScreens is the Lite surface list used on the landing page, README, and llms files.
	LiteScreens = "Landing, legal pages (/privacy, /terms, /cookies), 404, and healthcheck"
)

// Page is the view-model shared by public templates.
type Page struct {
	ProductName  string
	CheckoutURL  string
	SupportEmail string
	Domain       string
	PublicURL    string
	ProPriceEUR  int

	LegalEntityName    string
	LegalAddress       string
	LegalJurisdiction  string
	LegalContactEmail  string
	LegalEffectiveDate string

	ShowConsentBanner bool
	ShowConsentPanel  bool
	ConsentChosen     bool
	AnalyticsConsent  bool
	AnalyticsAllowed  bool
	GPCEnabled        bool
	ConsentRedirect   string
	ConsentSaved      bool

	// DiscloseProProcessors is set by the Pro edition so legal pages can name
	// Stripe, Resend, and the HttpOnly session cookie without forking templates.
	DiscloseProProcessors bool

	LiteRepoPublic bool

	// CanonicalPath is the clean route path without query strings (e.g. "/privacy").
	// Empty on 404 so Layout omits the canonical link.
	CanonicalPath string
	NoIndex       bool
	OGImageURL    string
	JSONLD        string
	StaticVersion string
}

// CanonicalURL returns PublicURL joined with CanonicalPath.
func (p Page) CanonicalURL() string {
	path := p.CanonicalPath
	if path == "" {
		path = "/"
	}
	return strings.TrimRight(p.PublicURL, "/") + path
}

// ResolvedOGImage returns the configured Open Graph image, or the static PNG fallback.
func (p Page) ResolvedOGImage() string {
	if strings.TrimSpace(p.OGImageURL) != "" {
		return p.OGImageURL
	}
	return strings.TrimRight(p.PublicURL, "/") + DefaultOGImagePath
}

// OGImageAlt is the accessible description of the Open Graph image.
func (p Page) OGImageAlt() string {
	return p.ProductName + ": " + KeywordPhrase
}

// PriceEUR returns the Pro price in euro.
func (p Page) PriceEUR() int {
	if p.ProPriceEUR > 0 {
		return p.ProPriceEUR
	}
	return DefaultProPriceEUR
}

// PriceAmount is the JSON-LD / machine price string.
func (p Page) PriceAmount() string {
	return fmt.Sprintf("%d", p.PriceEUR())
}

// PriceLabel is the euro amount, e.g. €49.
func (p Page) PriceLabel() string {
	return fmt.Sprintf("€%d", p.PriceEUR())
}

// PriceOneTime is the short offer label, e.g. €49 one-time.
func (p Page) PriceOneTime() string {
	return p.PriceLabel() + " one-time"
}

// LandingTitle is the homepage document title.
func (p Page) LandingTitle() string {
	return p.ProductName + ": " + KeywordPhrase + " (templ + HTMX)"
}

// LandingDescription is the homepage meta description.
func (p Page) LandingDescription() string {
	base := p.ProductName + " is a " + KeywordPhrase + " with Go stdlib, Postgres, templ, and HTMX. Lite is MIT"
	if p.CheckoutLive() {
		return base + "; Pro is a one-time " + p.PriceLabel() + " license."
	}
	return base + ". Pro is planned as a one-time " + p.PriceLabel() + " license and is not on sale yet."
}

// HeroSubtitle is the landing hero copy. Lite features stay distinct from Pro.
func (p Page) HeroSubtitle() string {
	lite := "Lite is free and MIT. It runs this landing with Go stdlib, Postgres, templ, and HTMX."
	if !p.ShowLiteRepo() {
		lite += " The Lite source code is not public yet."
	}
	if p.CheckoutLive() {
		return lite + " Pro adds auth, Stripe checkout, webhooks, and the customer portal."
	}
	return lite + " Pro will add auth, Stripe checkout, webhooks, and the customer portal. Join the Pro waitlist."
}

// ArchitectureCopy describes Lite and Pro without branch language.
func (p Page) ArchitectureCopy() string {
	copy := "Lite runs this landing. Pro is a separate edition that adds auth, Stripe billing, and mail."
	if p.ShowLiteRepo() {
		return copy + " The Lite source is public at " + p.LiteRepoHref() + "."
	}
	return copy + " The Lite source code is not public yet."
}

// HowItWorksIntro is the first How it works step.
func (p Page) HowItWorksIntro() string {
	if p.ShowLiteRepo() {
		return "Clone the Lite repo, copy .env.example to .env, and set DATABASE_URL."
	}
	return "Copy .env.example to .env and set DATABASE_URL. The Lite source code is not public yet."
}

// FinalCTACopy is the closing landing sentence.
func (p Page) FinalCTACopy() string {
	if p.ShowLiteRepo() {
		if p.CheckoutLive() {
			return "Clone Lite from the public repository, or get Pro."
		}
		return "Clone Lite from the public repository. Join the Pro waitlist for Pro."
	}
	if p.CheckoutLive() {
		return "The Lite source code is not public yet."
	}
	return "The Lite source code is not public yet. Pro is not on sale yet."
}

// DisplayHost is the public hostname shown in the footer.
func (p Page) DisplayHost() string {
	host := strings.TrimSpace(p.PublicURL)
	host = strings.TrimPrefix(host, "https://")
	host = strings.TrimPrefix(host, "http://")
	host = strings.TrimRight(host, "/")
	if host != "" {
		return host
	}
	return p.Domain
}

// ShowLiteRepo reports whether public GitHub links should render.
func (p Page) ShowLiteRepo() bool {
	return p.LiteRepoPublic && strings.TrimSpace(p.LiteRepoHref()) != ""
}

// CheckoutLive reports whether a checkout URL is configured.
func (p Page) CheckoutLive() bool {
	return strings.TrimSpace(p.CheckoutURL) != ""
}

// WaitlistMailto is the Pro waitlist link used when checkout is not live.
func (p Page) WaitlistMailto() string {
	return "mailto:" + p.SupportEmail + "?subject=gosprig%20Pro%20waitlist"
}

// CTAHref is the Get Pro destination, or the waitlist mailto when checkout is unset.
func (p Page) CTAHref() string {
	if p.CheckoutLive() {
		return p.CheckoutURL
	}
	return p.WaitlistMailto()
}

// HeaderCTALabel is the header buy or waitlist label.
func (p Page) HeaderCTALabel() string {
	if p.CheckoutLive() {
		return "Get Pro — " + p.PriceLabel()
	}
	return "Join the Pro waitlist"
}

// HeroCTALabel is the hero buy or waitlist label.
func (p Page) HeroCTALabel() string {
	if p.CheckoutLive() {
		return "Get Pro — " + p.PriceOneTime()
	}
	return "Join the Pro waitlist"
}

// PricingCTALabel is the pricing-card buy or waitlist label.
func (p Page) PricingCTALabel() string {
	if p.CheckoutLive() {
		return "Get Pro — " + p.PriceOneTime()
	}
	return "Join the Pro waitlist"
}

// FinalCTALabel is the closing buy or waitlist label.
func (p Page) FinalCTALabel() string {
	if p.CheckoutLive() {
		return "Get Pro — " + p.PriceLabel()
	}
	return "Join the Pro waitlist"
}

// LiteRepoHref is the Lite repository URL.
func (p Page) LiteRepoHref() string {
	return LiteRepoURL
}

// StaticHref appends the asset version query when one is set.
func (p Page) StaticHref(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return path
	}
	if strings.TrimSpace(p.StaticVersion) == "" {
		return path
	}
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return path + sep + "v=" + p.StaticVersion
}
