package web

import (
	"encoding/json"
	"strings"
)

// LandingJSONLD returns SoftwareApplication/Product plus FAQPage JSON-LD for /.
func LandingJSONLD(p Page) string {
	origin := strings.TrimRight(p.PublicURL, "/")
	checkout := p.CheckoutURL
	if checkout == "" || strings.HasPrefix(checkout, "#") || strings.HasPrefix(checkout, "/") {
		if strings.HasPrefix(checkout, "/") {
			checkout = origin + checkout
		} else {
			checkout = origin + "/"
		}
	}

	faq := make([]map[string]any, 0, len(FAQItems(p)))
	for _, item := range FAQItems(p) {
		faq = append(faq, map[string]any{
			"@type": "Question",
			"name":  item.Question,
			"acceptedAnswer": map[string]any{
				"@type": "Answer",
				"text":  item.Answer,
			},
		})
	}

	offers := make([]map[string]any, 0, 2)
	if p.ShowLiteRepo() {
		offers = append(offers, map[string]any{
			"@type":         "Offer",
			"name":          "Lite",
			"price":         "0",
			"priceCurrency": "EUR",
			"availability":  "https://schema.org/InStock",
			"url":           p.LiteRepoHref(),
			"description":   "Free MIT skeleton: " + LiteScreens + ", cookie consent, Postgres, templ/HTMX.",
		})
	}
	if p.CheckoutLive() {
		offers = append(offers, map[string]any{
			"@type":         "Offer",
			"name":          "Pro",
			"price":         p.PriceAmount(),
			"priceCurrency": "EUR",
			"availability":  "https://schema.org/InStock",
			"url":           checkout,
			"description":   "One-time " + p.PriceLabel() + " license: auth, Stripe billing, mail, and lifetime updates. VAT is calculated at checkout.",
			"priceSpecification": map[string]any{
				"@type":                 "UnitPriceSpecification",
				"price":                 p.PriceAmount(),
				"priceCurrency":         "EUR",
				"valueAddedTaxIncluded": false,
			},
		})
	}

	app := map[string]any{
		"@type":               []string{"SoftwareApplication", "Product"},
		"name":                p.ProductName,
		"description":         p.LandingDescription(),
		"url":                 origin + "/",
		"applicationCategory": "DeveloperApplication",
		"operatingSystem":     "Linux, macOS, Windows",
		"image":               p.ResolvedOGImage(),
	}
	if len(offers) > 0 {
		app["offers"] = offers
	}
	if p.ShowLiteRepo() {
		app["codeRepository"] = p.LiteRepoHref()
		app["sameAs"] = []string{p.LiteRepoHref()}
	}

	payload := map[string]any{
		"@context": "https://schema.org",
		"@graph": []any{
			app,
			map[string]any{
				"@type":      "FAQPage",
				"url":        origin + "/#faq",
				"mainEntity": faq,
			},
		},
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return "{}"
	}
	return string(b)
}
