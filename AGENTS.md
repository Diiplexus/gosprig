# AGENTS.md

Developer and coding-agent guide for **gosprig**.

Repository: https://github.com/Diiplexus/gosprig

## Fresh clone

```bash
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
- `PUBLIC_URL` / `DOMAIN` feed canonicals, sitemap, OG, and llms. Local default is `localhost:8080`. Production public origin is `https://gosprig.dev`.
- `PRO_PRICE_EUR` defaults to `49` and is the only source for landing, JSON-LD, and llms prices.
- `CHECKOUT_URL` defaults to empty. Unset or empty shows "Join the Pro waitlist" (`mailto:{SUPPORT_EMAIL}?subject=gosprig%20Pro%20waitlist`). Set a real checkout URL to restore Get Pro.
- `LITE_REPO_PUBLIC` defaults to `false`. Public GitHub links stay hidden until the Lite repo is public.

## Verification

```bash
make templ
make css
go vet ./...
go test ./...
go build ./cmd/server
make smoke
```

`make smoke` builds the server, starts it on a free port, and checks `/healthz`, landing copy, legal pages (including the site header and a link back to `/`), consent, GPC, canonical URLs, `/robots.txt`, `/sitemap.xml`, `/llms.txt`, favicon, static caching, and the styled 404. Set `SMOKE_BASE_URL` to run the same checks against an already running origin. Remote smoke fails if a canonical, sitemap, Open Graph, or llms URL contains `localhost`. If `SMOKE_BASE_URL` is a non-canonical public host, smoke asserts the 301 to `PUBLIC_URL` and then reads pages from the canonical origin. If `SMOKE_BASE_URL` is loopback and the process redirects to a public `PUBLIC_URL`, smoke keeps talking to the local process with `Host` set to the canonical host.

## Lite (`main`) vs Pro (`pro`)

- **Lite** lives on `main` (and Lite feature branches). It must stay free of Pro packages: do **not** add `internal/auth`, `internal/billing`, or `internal/mail` to `main`.
- **Pro** is a separate edition. It adds auth, Stripe billing, and mail. Never merge `pro` into `main`. After the owner splits remotes, Pro lives at `Diiplexus/gosprig-pro`.
- Legal pages (`/privacy`, `/terms`, `/cookies`) are customizable starting templates, not formal legal advice. That notice stays in the README and source comments, not on the rendered pages.

## Discoverability

Public files served by the app:

- `/robots.txt` — allows major crawlers and AI user-agents; points at the sitemap
- `/sitemap.xml` — public indexable routes only
- `/llms.txt` and `/llms-full.txt` — machine-readable product summary

Canonical URLs use the clean path (no `?saved=1` or `?consent=customize`). 404 responses send `noindex` and omit `<link rel="canonical">`.
