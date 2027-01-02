package httpserver

import (
	"os"
	"strconv"
	"strings"
)

const (
	defaultProductName  = "gosprig"
	defaultProPriceEUR  = 49
	defaultCheckoutURL  = ""
	defaultSupportMail  = "hello@gosprig.dev"
	defaultPolarPortal  = "https://polar.sh/gosprig/portal"
	liteRepoURL         = "https://github.com/Diiplexus/gosprig"
	ogImagePath         = "/static/og.png"
)

// Config holds runtime settings loaded from the environment.
type Config struct {
	ProductName    string
	CheckoutURL    string
	SupportEmail   string
	Domain         string
	PublicOrigin   string
	DatabaseURL    string
	HTTPAddr       string
	ProPriceEUR    int
	PolarPortalURL string
	UmamiWebsiteID string

	LegalEntityName    string
	LegalAddress       string
	LegalJurisdiction  string
	LegalContactEmail  string
	LegalEffectiveDate string

	OGImage        string
	LiteRepoPublic bool
}

// LoadConfig reads configuration from environment variables.
func LoadConfig() Config {
	support := envOr("SUPPORT_EMAIL", defaultSupportMail)
	return Config{
		ProductName:        envOr("PRODUCT_NAME", defaultProductName),
		CheckoutURL:        envOr("CHECKOUT_URL", defaultCheckoutURL),
		SupportEmail:       support,
		Domain:             envOr("DOMAIN", "localhost:8080"),
		PublicOrigin:       strings.TrimSpace(os.Getenv("PUBLIC_URL")),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		HTTPAddr:           envOr("HTTP_ADDR", ":8080"),
		ProPriceEUR:        envInt("PRO_PRICE_EUR", defaultProPriceEUR),
		PolarPortalURL:     envOr("POLAR_PORTAL_URL", defaultPolarPortal),
		UmamiWebsiteID:     strings.TrimSpace(os.Getenv("UMAMI_WEBSITE_ID")),
		LegalEntityName:    envOr("LEGAL_ENTITY_NAME", defaultProductName),
		LegalAddress:       envOr("LEGAL_ADDRESS", ""),
		LegalJurisdiction:  envOr("LEGAL_JURISDICTION", "Italy (EU)"),
		LegalContactEmail:  envOr("LEGAL_CONTACT_EMAIL", support),
		LegalEffectiveDate: envOr("LEGAL_EFFECTIVE_DATE", "2026-01-01"),
		OGImage:            strings.TrimSpace(os.Getenv("OG_IMAGE_URL")),
		LiteRepoPublic:     envBool("LITE_REPO_PUBLIC", false),
	}
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func envBool(key string, fallback bool) bool {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch raw {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}

// PublicURL returns a browsable origin for PUBLIC_URL or DOMAIN.
func (c Config) PublicURL() string {
	if origin := strings.TrimSpace(c.PublicOrigin); origin != "" {
		return normalizeOrigin(origin)
	}
	return originFromDomain(c.Domain)
}

func originFromDomain(domain string) string {
	d := strings.TrimSpace(domain)
	if d == "" {
		d = "localhost:8080"
	}
	return normalizeOrigin(d)
}

func normalizeOrigin(raw string) string {
	d := strings.TrimSpace(raw)
	d = strings.TrimRight(d, "/")
	if strings.HasPrefix(d, "http://") || strings.HasPrefix(d, "https://") {
		return d
	}
	scheme := "https"
	if strings.HasPrefix(d, "localhost") || strings.HasPrefix(d, "127.0.0.1") {
		scheme = "http"
	}
	return scheme + "://" + d
}

// DisplayHost is the hostname shown in the footer.
func (c Config) DisplayHost() string {
	origin := c.PublicURL()
	origin = strings.TrimPrefix(origin, "https://")
	origin = strings.TrimPrefix(origin, "http://")
	return origin
}

// CookieSecure reports whether cookies should set the Secure flag.
func (c Config) CookieSecure() bool {
	return strings.HasPrefix(c.PublicURL(), "https://")
}

// OGImageURL returns the configured Open Graph image, or the static PNG fallback.
func (c Config) OGImageURL() string {
	if c.OGImage != "" {
		return c.OGImage
	}
	return c.PublicURL() + ogImagePath
}

// PriceEUR returns the configured Pro price, defaulting to 49.
func (c Config) PriceEUR() int {
	if c.ProPriceEUR > 0 {
		return c.ProPriceEUR
	}
	return defaultProPriceEUR
}

// CheckoutLive reports whether a checkout URL is configured.
func (c Config) CheckoutLive() bool {
	return strings.TrimSpace(c.CheckoutURL) != ""
}

// LiteRepo returns the Lite GitHub URL.
func (c Config) LiteRepo() string {
	return liteRepoURL
}

// LegalAddressOrFallback returns the configured postal address or a contact hint.
func (c Config) LegalAddressOrFallback() string {
	if strings.TrimSpace(c.LegalAddress) != "" {
		return c.LegalAddress
	}
	return "Available on request via " + c.LegalContactEmail
}
