# gosprig: Go SaaS starter kit (templ + HTMX)

[![Go Report Card](https://goreportcard.com/badge/github.com/Diiplexus/gosprig)](https://goreportcard.com/report/github.com/Diiplexus/gosprig)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

**gosprig Lite** is the free, MIT-licensed edition of a Go SaaS starter kit. It ships a landing page, legal page templates, cookie consent, Postgres migrations, and deploy files. The official landing at [https://gosprig.dev](https://gosprig.dev) runs on this codebase.

## What Lite is

- Landing, `/privacy`, `/terms`, `/cookies`, a styled 404, and `/healthz`
- Go stdlib `net/http` (1.22+ routing), no framework
- templ + HTMX + Tailwind standalone (no Node)
- PostgreSQL and SQL migrations with goose
- `Dockerfile`, Compose files, `.env.example`, and a Makefile
- Privacy, Terms, and Cookie pages plus a first-party EU/US consent banner (`POST /consent`, Global Privacy Control)

The `/privacy`, `/terms`, and `/cookies` pages are customizable starting templates, not formal legal advice. Set the `LEGAL_*` env vars and have qualified counsel review the copy before production.

## What Lite is not

Lite does not include authentication, Stripe billing, transactional mail, a protected `/app`, OAuth, 2FA, RBAC, multi-tenancy, or an admin panel. Auth, billing, and mail belong to the separate Pro edition.

## Lite vs Pro

| | Lite (free, MIT) | Pro (€49 + VAT) |
|---|---|---|
| Screens | Landing, legal pages (/privacy, /terms, /cookies), 404, and healthcheck | Landing, login/signup, pricing, `/app`, account/billing |
| Go stdlib net/http, templ/HTMX, Tailwind standalone, Postgres | yes | yes |
| Auth, sessions, Stripe Checkout/webhooks/portal, Mailer/Resend | no | yes |
| Optional Plausible/Umami | no | yes, gated by cookie consent |
| Lifetime updates | no | yes |

## Requirements

- Go 1.22+
- Docker with the Compose plugin, or an existing Postgres `DATABASE_URL`
- `curl` (Tailwind standalone download and smoke checks)
- Git

## Quickstart

From a fresh clone:

```bash
git clone https://github.com/Diiplexus/gosprig.git
cd gosprig
cp .env.example .env
make dev
```

Then open [http://localhost:8080](http://localhost:8080).

`make dev` generates templ, builds Tailwind standalone CSS, starts Postgres, runs migrations, and serves the app. templ is pinned with `go run` to the version in `go.mod`. The Tailwind standalone binary is downloaded into `bin/` and cached.

The landing page can also run without Postgres if `DATABASE_URL` is unset.

Local `.env.example` values are for development. Before you put a site on the internet, replace the product defaults listed under [Brand and identity](#brand-and-identity).

## Tests

```bash
make templ
make css
go vet ./...
go test ./...
go build ./cmd/server
make smoke
```

`make smoke` builds the server, starts it on a free port, and checks `/healthz`, landing copy, legal pages, `/thanks`, consent, Global Privacy Control, canonical URLs, `/robots.txt`, `/sitemap.xml`, `/llms.txt`, favicon, and the styled 404.

## Deploy

Two documented paths:

- **Fly.io** is the path [https://gosprig.dev](https://gosprig.dev) uses today. It serves the landing without Postgres. See [DEPLOY.md](DEPLOY.md#flyio).
- **Hetzner** with Docker Compose and Caddy is an alternative for people using this kit. See [DEPLOY.md](DEPLOY.md#hetzner-vps).

## Brand and identity

This repository ships with the gosprig defaults used by the official landing. If you are building your own product from the kit, replace these before deploy:

| Value | Default | Where to change it |
|---|---|---|
| Product name | `gosprig` | `PRODUCT_NAME` |
| Support address | `hello@gosprig.dev` | `SUPPORT_EMAIL` (also the code default in `internal/http/config.go`) |
| Local / public host | `localhost:8080` locally; `gosprig.dev` in `fly.toml` | `DOMAIN` and `PUBLIC_URL` |
| Fly app name | `gosprig` | `app` in `fly.toml` |
| Legal entity, address, jurisdiction | `gosprig`, empty address, `Italy (EU)` | `LEGAL_*` |
| Lite GitHub URL | `https://github.com/Diiplexus/gosprig` | hardcoded in `web/page.go` and `internal/http/config.go` |
| GitHub links on the landing | `true` in `fly.toml`; code default `false` | `LITE_REPO_PUBLIC` |
| Umami Cloud website ID | official public ID in `fly.toml`; code and `.env.example` default empty | `UMAMI_WEBSITE_ID` |
| Polar checkout link | official Polar URL in `fly.toml`; code and `.env.example` default empty | `CHECKOUT_URL` |
| Go module path | `github.com/Diiplexus/gosprig` | `go.mod` and Go imports |

`fly.toml` keeps `app = "gosprig"`, the `gosprig.dev` env, `LITE_REPO_PUBLIC=true`, the official Umami Cloud website ID, and the official Polar `CHECKOUT_URL` so the live landing can still be deployed with `fly deploy --ha=false` and keep the GitHub links, cookieless statistics, and Pro buy button. Kit users must edit `fly.toml` before running that command, or Fly will target the official app name, domain, Umami website, and Polar checkout. Change or remove `UMAMI_WEBSITE_ID` and `CHECKOUT_URL` the same way as the other gosprig.dev defaults.

`docker-compose.prod.yml` falls back to `PUBLIC_URL=https://gosprig.dev` when that variable is unset. Set `PUBLIC_URL` and `DOMAIN` in `.env` before a Compose deploy.

The Pro waitlist `mailto:` subject is `gosprig Pro waitlist` even if you change `PRODUCT_NAME`. Edit `WaitlistMailto` in `web/page.go` if you rebrand.

## Structure

```
cmd/server         entrypoint
internal/http      handlers + middleware
internal/db        goose migrations + queries
web/               templ components (landing, legal pages, consent banner)
AGENTS.md          setup and verification notes for coding agents
DEPLOY.md          Fly.io and Hetzner deploy paths
THIRD_PARTY.md     bundled asset and dependency notices
```

## Pro

Pro is a separate edition. It is not part of this repository. The Pro price is €49 + VAT. The official `fly.toml` sets `CHECKOUT_URL` to the Polar checkout link, so [https://gosprig.dev/#pricing](https://gosprig.dev/#pricing) shows the buy button. Code and `.env.example` leave `CHECKOUT_URL` empty, which shows the Pro waitlist. After payment, buyers land on `/thanks` and download the Pro zip from the Polar customer portal.

## License

Lite is MIT licensed. See [LICENSE](LICENSE). Bundled HTMX, generated Tailwind CSS, and Go module notices are listed in [THIRD_PARTY.md](THIRD_PARTY.md).
