# AGENTS.md

Developer and coding-agent guide for **gosprig**.

Repository: https://github.com/Diiplexus/gosprig

## Fresh clone

```bash
git clone https://github.com/Diiplexus/gosprig.git
cd gosprig
cp .env.example .env && make dev
```

Requires Go 1.22+, Docker (or an existing Postgres `DATABASE_URL`), and `curl`. `make dev` generates templ, builds Tailwind standalone CSS, starts Postgres, runs migrations, and serves http://localhost:8080.

The landing page can also run without Postgres if `DATABASE_URL` is unset.

## Repository structure

```
cmd/server         process entry, migrations, graceful shutdown
internal/http      handlers, consent cookie, legal pages, robots/sitemap/llms
internal/db        Postgres pool + goose migrations
web/               templ components (layout, landing, legal, 404)
scripts/smoke.sh   boot the binary and assert health, legal, consent, SEO files
```

## Brand and public config

- `PRODUCT_NAME` defaults to `gosprig`. Keep the search phrase **Go SaaS starter kit** next to the brand in the title, H1, README, and `llms.txt`.
- `PUBLIC_URL` / `DOMAIN` feed canonicals, sitemap, OG, and llms. Local default is `localhost:8080`. The official landing origin is `https://gosprig.dev`.
- `PRO_PRICE_EUR` defaults to `49` and is the only source for landing, JSON-LD, and llms prices. Public price labels use `€49 + VAT`.
- `CHECKOUT_URL` defaults to empty in code and `.env.example`. Unset or empty shows "Join the Pro waitlist" (`mailto:{SUPPORT_EMAIL}?subject=gosprig%20Pro%20waitlist`). `fly.toml` sets the official Polar checkout URL so the gosprig.dev landing shows the buy button. Kit users must change or remove it.
- `POLAR_PORTAL_URL` defaults to `https://polar.sh/gosprig/portal` and is linked from `/thanks`.
- `SUPPORT_EMAIL` defaults to `hello@gosprig.dev`.
- `LITE_REPO_PUBLIC` defaults to `false` in code. `fly.toml` sets it to `true` so the official landing keeps GitHub links after `fly deploy --ha=false`.
- `UMAMI_WEBSITE_ID` defaults to empty. When set, the layout loads cookieless Umami Cloud unless `Sec-GPC: 1`. `fly.toml` sets the official public website ID. Kit users must change or remove it.
- Kit users must replace `fly.toml` `app`, domain, product env, `LITE_REPO_PUBLIC`, `UMAMI_WEBSITE_ID`, and `CHECKOUT_URL` before `fly deploy --ha=false`. The checked-in Fly config is the official landing config.

## Verification

```bash
make templ
make css
go vet ./...
go test ./...
go build ./cmd/server
make smoke
```

`make smoke` builds the server, starts it on a free port, and checks `/healthz`, landing copy, legal pages (including the site header and a link back to `/`), `/thanks`, consent, GPC, canonical URLs, `/robots.txt`, `/sitemap.xml`, `/llms.txt`, favicon, static caching, and the styled 404. Set `SMOKE_BASE_URL` to run the same checks against an already running origin. Remote smoke fails if a canonical, sitemap, Open Graph, or llms URL contains `localhost`. If `SMOKE_BASE_URL` is a non-canonical public host, smoke asserts the 301 to `PUBLIC_URL` and then reads pages from the canonical origin. If `SMOKE_BASE_URL` is loopback and the process redirects to a public `PUBLIC_URL`, smoke keeps talking to the local process with `Host` set to the canonical host.

## Lite and Pro

- This repository is the Lite edition. It must stay free of Pro packages: do **not** add `internal/auth`, `internal/billing`, or `internal/mail`.
- Pro is a separate edition. It adds auth, Stripe billing, and mail.
- Legal pages (`/privacy`, `/terms`, `/cookies`) are customizable starting templates, not formal legal advice. That notice stays in the README and source comments, not on the rendered pages.

## Discoverability

Public files served by the app:

- `/robots.txt` — allows major crawlers and AI user-agents; points at the sitemap
- `/sitemap.xml` — public indexable routes only (`/thanks` is omitted)
- `/llms.txt` and `/llms-full.txt` — machine-readable product summary with Markdown links

Canonical URLs use the clean path (no `?saved=1` or `?consent=customize`). 404 and `/thanks` responses send `noindex` and omit `<link rel="canonical">`. `/thanks` is the Polar Success URL and does not echo `checkout_id`.
