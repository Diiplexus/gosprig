package web

// FAQItem is one landing-page question and answer. The landing copy and FAQPage
// JSON-LD both read from FAQItems so they cannot drift.
type FAQItem struct {
	Question string
	Answer   string
}

// FAQItems is the single source of landing FAQ copy.
func FAQItems(p Page) []FAQItem {
	codeAnswer := "No. The Lite source code is not public yet. This landing runs on Lite."
	if p.ShowLiteRepo() {
		codeAnswer = "Yes — Lite is public at " + p.LiteRepoHref() + " and runs this page."
	}
	supportAnswer := "No 1:1 support. Docs and commented code. That's why Pro is " + p.PriceLabel() + " and not €499."
	if p.ShowLiteRepo() {
		supportAnswer = "No 1:1 support. Docs, commented code and GitHub Issues for bugs. That's why Pro is " + p.PriceLabel() + " and not €499."
	}
	checkoutQ := "Can I buy Pro today?"
	checkoutA := "No. Pro is not on sale yet. Join the Pro waitlist and we will email you when checkout opens. The price is " + p.PriceLabel() + "."
	if p.CheckoutLive() {
		checkoutQ = "How does Pro checkout work?"
		checkoutA = "Use Buy " + p.ProductName + " Pro on this page. Checkout is handled by Polar, which calculates VAT at checkout. After payment you receive the Pro zip with full source code. The Pro code uses Stripe so you can charge your own customers."
	}
	return []FAQItem{
		{
			Question: "Is there support?",
			Answer:   supportAnswer,
		},
		{
			Question: "What's NOT included?",
			Answer:   "On purpose: no Mailchimp, no LLM API wrappers, no custom metrics dashboard, no OAuth, no 2FA, no RBAC, no multi-tenancy, no admin panel. No bloat — pure Go stdlib + Stripe + Resend. Add what your product actually needs.",
		},
		{
			Question: checkoutQ,
			Answer:   checkoutA,
		},
		{
			Question: "Can I swap Resend?",
			Answer:   "Yes — implement the Mailer interface.",
		},
		{
			Question: "Why Go and not Next.js?",
			Answer:   "One binary, low memory, cheap hosting, no JS build churn.",
		},
		{
			Question: "Can I see the code first?",
			Answer:   codeAnswer,
		},
		{
			Question: "License?",
			Answer:   "Lite: MIT. Pro: unlimited own/client projects; don't resell the boilerplate itself.",
		},
		{
			Question: "Which Go version?",
			Answer:   "1.22+.",
		},
	}
}
