# Deploy Lite

The Lite landing can go live on Fly.io without Postgres, or on a Hetzner VPS with Docker Compose and Caddy. Both paths keep the Hetzner notes below.

## Fly.io

This path serves the landing from the existing `Dockerfile`. Leave `DATABASE_URL` unset. The process listens on `:8080`, `/healthz` returns 200 without a database, and `fly.toml` already sets the public non-secret env.

1. Install [flyctl](https://fly.io/docs/flyctl/install/) and sign in. Create the app only when you are ready to deploy: `fly apps create gosprig`.
2. From the repo root: `fly deploy --ha=false`.
3. Add the custom hostname: `fly certs add gosprig.dev`.
4. Point DNS at Fly. For `gosprig.dev`, create the records `fly certs show gosprig.dev` prints (typically `A`/`AAAA` for the apex, or `CNAME` for a subdomain). Wait until the certificate is issued.
5. Smoke the live origin. Canonicals should still use `https://gosprig.dev`. `https://gosprig.fly.dev` and `https://www.gosprig.dev` 301 to `https://gosprig.dev`; `/healthz` stays 200 on every host:

```bash
SMOKE_BASE_URL=https://gosprig.dev ./scripts/smoke.sh
curl -fsSI https://gosprig.fly.dev/
curl -fsS https://gosprig.dev/healthz
curl -fsS -H "Host: gosprig.fly.dev" https://gosprig.dev/healthz
```

`fly.toml` sets `HTTP_ADDR`, `PUBLIC_URL`, `DOMAIN`, `PRODUCT_NAME`, `PRO_PRICE_EUR`, and `LITE_REPO_PUBLIC`. Leave `CHECKOUT_URL` unset until a checkout provider is chosen; the landing then shows the Pro waitlist. `SUPPORT_EMAIL` and `LEGAL_*` are optional and default in the app. No secret is required for this landing-only deploy.

Managed Postgres is optional later. Attach it only when a feature needs a database, then set `DATABASE_URL` as a Fly secret. The Hetzner Compose path below still runs Postgres on the VPS.

## Hetzner VPS

This is the VPS path for the free Lite edition: one small Hetzner Cloud VPS, Docker Compose, and Caddy with automatic HTTPS. The Lite landing page is ready to go live as soon as DNS points at the server and the public env vars are set.

Current Hetzner cost-optimized entry (checked against [Hetzner Cloud](https://www.hetzner.com/cloud/cost-optimized/)): **CX23** from **€5.99/month** excl. VAT with IPv4 included (2 vCPU, 4 GB RAM, 40 GB NVMe). Stock varies; confirm the price in the Hetzner Console before you create the server. A Go binary plus Postgres and Caddy fit comfortably on that box.

## 1. Single VPS with Docker Compose + Caddy

### Create the server

1. In [Hetzner Console](https://console.hetzner.cloud/), create a project and add an **Ubuntu 24.04** server (CX23 or another small plan).
2. Add your SSH key. Enable backups if you want snapshots; they are optional and billed separately.
3. Note the public IPv4 address.
4. Create an `A` record for your domain (for the official landing, `gosprig.dev`) pointing at that IPv4. Add `AAAA` if you use IPv6.
5. Open inbound **22**, **80**, and **443** in the Hetzner firewall (and in `ufw` if you enable it). Leave Postgres and port 8080 closed to the internet; Caddy is the only public HTTP entrypoint.

### Install Docker

SSH in as root (or a sudo user) and install Docker Engine plus the Compose plugin:

```bash
apt-get update
apt-get install -y ca-certificates curl
install -m 0755 -d /etc/apt/keyrings
curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
chmod a+r /etc/apt/keyrings/docker.asc
echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu $(. /etc/os-release && echo "$VERSION_CODENAME") stable" > /etc/apt/sources.list.d/docker.list
apt-get update
apt-get install -y docker-ce docker-ce-cli containerd.io docker-compose-plugin
```

### Ship the app

On the VPS:

```bash
git clone https://github.com/Diiplexus/gosprig.git
cd gosprig
cp .env.example .env
```

The GitHub clone URL works after the owner renames the repository to `Diiplexus/gosprig`. Until then, clone the current private remote and keep `LITE_REPO_PUBLIC=false`.

Edit `.env` and set the go-live checklist below. Then:

```bash
docker compose -f docker-compose.prod.yml up -d --build
docker compose -f docker-compose.prod.yml ps
curl -fsS "https://$DOMAIN/healthz"
```

Caddy requests a Let's Encrypt certificate for `{$DOMAIN}` on first boot. DNS must already resolve to this VPS, and ports 80/443 must be reachable.

To update later:

```bash
git pull
docker compose -f docker-compose.prod.yml up -d --build
```

### Go-live env checklist

Set these in `.env` **before** `docker compose -f docker-compose.prod.yml up`:

| Variable | Example | Why |
|---|---|---|
| `PRODUCT_NAME` | `gosprig` | Shown on the landing page, 404, and page titles |
| `DOMAIN` | `gosprig.dev` | Public hostname. **No** `https://` prefix and **no** port. Caddy uses this for Let's Encrypt |
| `PUBLIC_URL` | `https://gosprig.dev` | Canonicals, sitemap, OG, and llms. Falls back to `DOMAIN` when unset |
| `CHECKOUT_URL` | leave empty until checkout is chosen | Empty shows "Join the Pro waitlist". Set a real checkout URL to restore Get Pro |
| `SUPPORT_EMAIL` | `hello@gosprig.dev` | Footer, refund copy, and `mailto:` links |
| `PRO_PRICE_EUR` | `49` | Landing, JSON-LD offers, and llms price |
| `LITE_REPO_PUBLIC` | `false` | Set `true` only after `https://github.com/Diiplexus/gosprig` is public |
| `LEGAL_ENTITY_NAME` | `Acme SRL` | Controller / contracting party on `/privacy`, `/terms`, and `/cookies` |
| `LEGAL_ADDRESS` | `Via Roma 1, Milan` | Postal address shown on the legal pages |
| `LEGAL_JURISDICTION` | `Italy (EU)` | Governing law on `/terms` |
| `LEGAL_CONTACT_EMAIL` | `privacy@gosprig.dev` | Privacy contact. Falls back to `SUPPORT_EMAIL` when empty |
| `LEGAL_EFFECTIVE_DATE` | `2026-01-01` | Effective date printed on the legal pages |
| `OG_IMAGE_URL` | `https://gosprig.dev/static/og.png` | Optional Open Graph image. Defaults to `/static/og.png` |
| `POSTGRES_PASSWORD` | long random string | Required by `docker-compose.prod.yml`; do not reuse the local `gosprig` default |

The `/privacy`, `/terms`, and `/cookies` templates cover EU GDPR/ePrivacy and US CCPA/CPRA starting points, including cookie consent and Global Privacy Control. They are **customizable starting templates, not formal legal advice**.

`HTTP_ADDR` stays `:8080` inside the container. `DATABASE_URL` is set by Compose to the internal `db` service.

Local `.env.example` values (`localhost:8080`, empty `CHECKOUT_URL`) are safe for development. Set `PUBLIC_URL` and `DOMAIN` before the landing page is public.

## 2. Multiple Go apps on the same VPS (~€0 marginal cost)

The VPS is already paid for. Extra Go apps are additional Compose projects behind the same Caddy (or a shared Caddy container), each with its own hostname.

Pattern:

1. Keep one Caddy process bound to 80/443.
2. Put every app container on a shared Docker network, for example `web`.
3. Give each app a unique hostname (`app2.gosprig.dev`) with its own DNS `A` record to the same IPv4.
4. Add a site block to the Caddyfile (or a second Caddyfile imported by the first):

```caddy
gosprig.dev {
	encode gzip
	reverse_proxy app:8080
}

app2.gosprig.dev {
	encode gzip
	reverse_proxy app2:8080
}
```

5. Run the second app with Compose, attach it to `web`, and do **not** publish its port on the host.

Each extra static Go binary typically uses tens of MB of RAM. Postgres can be one instance with a separate database per app, or one Postgres container per app if you prefer isolation. TLS certificates are issued per hostname at no extra Caddy cost.

If you already run this Lite stack, the `caddy` service in `docker-compose.prod.yml` is the shared proxy: attach the next app to the `web` network and extend `Caddyfile`.

## 3. Alternatives

**Coolify.** Install [Coolify](https://coolify.io/) on the same Hetzner VPS if you want a UI for deploys, env vars, and Let's Encrypt. Point it at this repo's `Dockerfile`. You still set `PRODUCT_NAME`, `DOMAIN`, `CHECKOUT_URL`, and `SUPPORT_EMAIL`. Coolify replaces the hand-written Caddy Compose file; the Go image stays the same.

**Cloudflare Tunnel.** Run `cloudflared` on the VPS and publish the app through Cloudflare instead of opening 80/443. Useful when you want Cloudflare's proxy, WAF, or when the host cannot receive inbound HTTP. Set `DOMAIN` to the public hostname Cloudflare serves. Caddy is optional in this setup because Cloudflare terminates TLS.

## Local production-like check

You can boot the production Compose file on a laptop, but Let's Encrypt will not issue a certificate for `localhost`. Use the development stack for day-to-day work:

```bash
cp .env.example .env
make dev
```

Then open [http://localhost:8080](http://localhost:8080).
