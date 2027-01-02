package web

import (
	"fmt"
	"strings"
)

const (
	// LiteRepoURL is the Lite GitHub repository. Public links stay hidden until
	// LITE_REPO_PUBLIC is true.
	LiteRepoURL = "https://github.com/Diiplexus/gosprig"

	// DefaultOGImagePath is the fallback Open Graph image path.
	DefaultOGImagePath = "/static/og.png"
	// OGImageWidth is the Open Graph image width in pixels.
	OGImageWidth = 1200
	// OGImageHeight is the Open Graph image height in pixels.
	OGImageHeight = 630
	// OGImageType is the Open Graph image MIME type.
	OGImageType = "image/png"
	// DefaultProPriceEUR is the default Pro price in euro.
	DefaultProPriceEUR = 49
	// KeywordPhrase is the search phrase kept next to the product name.
	KeywordPhrase = "Go SaaS starter kit"
	// DefaultPolarPortal is the Polar customer portal used when POLAR_PORTAL_URL is unset.
	DefaultPolarPortal = "https://polar.sh/gosprig/portal"

	// LiteScreens is the Lite surface list used on the landing page, README, and llms files.
	LiteScreens = "Landing, legal pages (/privacy, /terms, /cookies), 404, and healthcheck"
)

// LiteVsProRow is one comparison row shared by llms.txt and the README table.
type LiteVsProRow struct {
	Feature string
	Lite    string
	Pro     string
}

// LiteVsProRows is the Lite vs Pro table used in llms.txt, llms-full.txt, and the README.
func LiteVsProRows() []LiteVsProRow {
	return []LiteVsProRow{
		{Feature: "Screens", Lite: LiteScreens, Pro: "Landing, login/signup, pricing, `/app`, account/billing"},
		{Feature: "Go stdlib net/http, templ/HTMX, Tailwind standalone, Postgres", Lite: "yes", Pro: "yes"},
		{Feature: "Auth, sessions, Stripe Checkout/webhooks/portal, Mailer/Resend", Lite: "no", Pro: "yes"},
		{Feature: "Optional Plausible/Umami", Lite: "no", Pro: "yes, gated by cookie consent"},
		{Feature: "Lifetime updates", Lite: "no", Pro: "yes"},
	}
}

// Page is the view-model shared by public templates.
type Page struct {
	ProductName    string
	CheckoutURL    string
	SupportEmail   string
	Domain         string
	PublicURL      string
	ProPriceEUR    int
	PolarPortalURL string
	UmamiWebsiteID string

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

	// ThanksPage is set on /thanks so the header can swap the sales CTA for the Polar portal.
	ThanksPage bool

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

// PriceLabel is the consumer-facing Pro price, e.g. €49 + VAT.
func (p Page) PriceLabel() string {
	return fmt.Sprintf("€%d + VAT", p.PriceEUR())
}

// PriceOneTime is the short offer label, e.g. €49 + VAT.
func (p Page) PriceOneTime() string {
	return p.PriceLabel()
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
	return base + ". Pro is a one-time " + p.PriceLabel() + " license and is not on sale yet."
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

// CTAHref is the Pro checkout destination, or the waitlist mailto when checkout is unset.
func (p Page) CTAHref() string {
	if p.CheckoutLive() {
		return p.CheckoutURL
	}
	return p.WaitlistMailto()
}

// BuyCTALabel is the live-checkout buy button text.
func (p Page) BuyCTALabel() string {
	return "Buy " + p.ProductName + " Pro, " + p.PriceLabel()
}

// BuyNote is the short line under the live-checkout buy button.
func (p Page) BuyNote() string {
	return "One-time payment, zip with full source code, commercial license, VAT calculated at checkout by Polar."
}

// HeaderCTALabel is the header buy or waitlist label.
func (p Page) HeaderCTALabel() string {
	if p.CheckoutLive() {
		return p.BuyCTALabel()
	}
	return "Join the Pro waitlist"
}

// HeroCTALabel is the hero buy or waitlist label.
func (p Page) HeroCTALabel() string {
	if p.CheckoutLive() {
		return p.BuyCTALabel()
	}
	return "Join the Pro waitlist"
}

// PricingCTALabel is the pricing-card buy or waitlist label.
func (p Page) PricingCTALabel() string {
	if p.CheckoutLive() {
		return p.BuyCTALabel()
	}
	return "Join the Pro waitlist"
}

// FinalCTALabel is the closing buy or waitlist label.
func (p Page) FinalCTALabel() string {
	if p.CheckoutLive() {
		return p.BuyCTALabel()
	}
	return "Join the Pro waitlist"
}

// CTAEventName is the Umami event for Pro buy or waitlist clicks.
func (p Page) CTAEventName() string {
	if p.CheckoutLive() {
		return "buy-pro-click"
	}
	return "waitlist-click"
}

// HeaderCTAHref is the header destination: Polar portal on /thanks, otherwise the sales CTA.
func (p Page) HeaderCTAHref(onLanding bool) string {
	if p.ThanksPage {
		return p.ResolvedPolarPortalURL()
	}
	url := p.CTAHref()
	if !onLanding && len(url) > 0 && url[0] == '#' {
		return "/" + url
	}
	return url
}

// HeaderCTAText is the header button label.
func (p Page) HeaderCTAText() string {
	if p.ThanksPage {
		return "Customer portal"
	}
	return p.HeaderCTALabel()
}

// ResolvedPolarPortalURL returns the Polar customer portal URL.
func (p Page) ResolvedPolarPortalURL() string {
	if strings.TrimSpace(p.PolarPortalURL) != "" {
		return p.PolarPortalURL
	}
	return DefaultPolarPortal
}

// UmamiEnabled reports whether a Umami Cloud website ID is configured.
func (p Page) UmamiEnabled() bool {
	return strings.TrimSpace(p.UmamiWebsiteID) != ""
}

// ShowUmamiScript reports whether the cookieless Umami snippet should render.
func (p Page) ShowUmamiScript() bool {
	return p.UmamiEnabled() && !p.GPCEnabled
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
