# gosprig: Go SaaS starter kit (templ + HTMX)

Free, MIT-licensed Go SaaS starter kit. **The official landing at https://gosprig.dev runs on this exact repo.**

## What you get (free)
- Screens: landing, legal pages (/privacy, /terms, /cookies), 404, and healthcheck
- Go stdlib `net/http` (1.22+ routing), no framework
- templ + HTMX + Tailwind standalone (no Node)
- PostgreSQL + SQL migrations with goose
- Dockerfile, docker-compose.yml, .env.example, Makefile
- Privacy, Terms, and Cookie pages plus a first-party EU/US consent banner (`POST /consent`, Global Privacy Control)

The included `/privacy`, `/terms`, and `/cookies` pages are customizable starting templates, not formal legal advice. Set the `LEGAL_*` env vars and have qualified counsel review the copy before production. The public pages do not show that notice.

## Run it in 2 commands
```bash
cp .env.example .env
make dev   # Postgres + migrations + server on http://localhost:8080
```

Requires Go 1.22+, Docker, and `curl`. `make dev` pins `templ` via `go run` (version from `go.mod`) and downloads the Tailwind standalone binary into `bin/` (cached; no Node).

Verify a fresh clone:

```bash
make smoke
```

## Deploy
See **[DEPLOY.md](DEPLOY.md)** for Fly.io (landing without Postgres) and a low-cost Hetzner VPS with Docker Compose + Caddy (automatic HTTPS), plus notes on hosting more Go apps on the same machine.

## Structure
```
cmd/server         entrypoint
internal/http      handlers + middleware
internal/db        goose migrations + queries
web/               templ components (landing, legal pages, consent banner)
AGENTS.md          setup, verification, and Lite/Pro boundary rules for agents
```
Pro is a separate edition that adds `internal/auth`, `internal/billing` and `internal/mail`.

## Lite vs Pro
| | Lite (free, MIT) | Pro (€49 one-time) |
|---|---|---|
| Screens | Landing, legal pages (/privacy, /terms, /cookies), 404, and healthcheck | Landing, Login/Signup, Pricing, protected `/app` (plan status), Account/Billing |
| Go stdlib `net/http` (1.22+ routing) | ✅ | ✅ |
| templ + HTMX + Tailwind standalone (no Node) | ✅ | ✅ |
| PostgreSQL + SQL migrations (goose) | ✅ | ✅ |
| Dockerfile + docker-compose.yml + .env.example + Makefile | ✅ | ✅ |
| Auth: email/password (Argon2/bcrypt), HttpOnly session cookie stored in Postgres | — | ✅ |
| `RequireAuth` / `RequirePaid` middlewares | — | ✅ |
| Stripe Checkout (one-time + subscription) | — | ✅ |
| Idempotent, signature-verified Stripe webhooks | — | ✅ |
| Stripe Customer Portal | — | ✅ |
| `Mailer` interface + Resend over plain HTTP (no SDK) + stdout fallback; welcome + payment emails | — | ✅ |
| Optional Plausible/Umami snippet in layout | — | ✅ |
| Lifetime updates | — | ✅ |

Not included in either, on purpose: Mailchimp, LLM wrappers, metrics dashboard, OAuth, 2FA, RBAC, multi-tenancy, admin panel.

Need auth and payments? Pro is not on sale yet. The planned launch price is €49 one-time. See **[pricing](https://gosprig.dev/?utm_source=github&utm_medium=readme&utm_campaign=launch#pricing)**. Set `CHECKOUT_URL` when a checkout provider is chosen.

## License
MIT. Issues and PRs welcome.
