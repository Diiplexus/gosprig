#!/usr/bin/env bash
# Boot the Lite server and verify healthz, landing copy, legal pages, consent, GPC, SEO files, and the styled 404.
# If SMOKE_BASE_URL is set, run against that origin instead of starting a local server.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

PORT="${SMOKE_PORT:-18080}"
ADDR="127.0.0.1:${PORT}"
BIN="${SMOKE_BIN:-$ROOT/bin/server}"
REMOTE=0
CURL_HOST=""
if [[ -n "${SMOKE_BASE_URL:-}" ]]; then
  REMOTE=1
  BASE="${SMOKE_BASE_URL%/}"
else
  BASE="http://${ADDR}"
fi

smoke_curl() {
  if [[ -n "${CURL_HOST:-}" ]]; then
    curl -H "Host: ${CURL_HOST}" "$@"
  else
    curl "$@"
  fi
}

base_host() {
  local raw="${1#http://}"
  raw="${raw#https://}"
  raw="${raw%%/*}"
  raw="${raw%%:*}"
  printf '%s' "$raw"
}

is_loopback_base() {
  local host
  host="$(base_host "$1")"
  [[ "$host" == "localhost" || "$host" == "127.0.0.1" || "$host" == "::1" ]]
}

PRODUCT_NAME="${SMOKE_PRODUCT_NAME:-Acme Smoke}"
CHECKOUT_URL="${SMOKE_CHECKOUT_URL:-https://checkout.example/smoke}"
SUPPORT_EMAIL="${SMOKE_SUPPORT_EMAIL:-help@smoke.test}"
DOMAIN="${SMOKE_DOMAIN:-smoke.test}"
PRO_PRICE_EUR="${SMOKE_PRO_PRICE_EUR:-49}"
LEGAL_ENTITY_NAME="${SMOKE_LEGAL_ENTITY_NAME:-Acme Smoke SRL}"
LEGAL_ADDRESS="${SMOKE_LEGAL_ADDRESS:-Via Smoke 1, Milan}"
LEGAL_JURISDICTION="${SMOKE_LEGAL_JURISDICTION:-Italy (EU)}"
LEGAL_CONTACT_EMAIL="${SMOKE_LEGAL_CONTACT_EMAIL:-privacy@smoke.test}"
LEGAL_EFFECTIVE_DATE="${SMOKE_LEGAL_EFFECTIVE_DATE:-2026-03-15}"
ORIGIN="https://${DOMAIN}"

# Fail if leftover placeholders or the retired brand remain in source.
# Patterns are split so this script does not match itself.
brand_re='\[PRODUCT_''NAME\]|\[DOM''AIN\]|\[CHECKOUT_''URL\]|example''\.com|Go''SaaS'
if grep -RInE --exclude-dir=.git --exclude-dir=bin --exclude-dir=tmp --exclude=htmx.min.js \
  "$brand_re" \
  "$ROOT" >/tmp/gosprig-smoke-brand.txt 2>/dev/null; then
  echo "smoke: leftover placeholder or retired brand:" >&2
  cat /tmp/gosprig-smoke-brand.txt >&2
  rm -f /tmp/gosprig-smoke-brand.txt
  exit 1
fi
rm -f /tmp/gosprig-smoke-brand.txt

LOG="$(mktemp -t gosprig-smoke.XXXXXX)"
COOKIE_JAR=""
PID=""
cleanup() {
  if [[ -n "${PID:-}" ]] && kill -0 "$PID" 2>/dev/null; then
    kill -TERM "$PID" 2>/dev/null || true
    wait "$PID" 2>/dev/null || true
  fi
  rm -f "$LOG" "$COOKIE_JAR"
}
trap cleanup EXIT

if [[ "$REMOTE" -eq 0 ]]; then
  if [[ ! -x "$BIN" ]]; then
    echo "smoke: missing binary $BIN (run make build)" >&2
    exit 1
  fi

  if command -v lsof >/dev/null 2>&1 && lsof -iTCP:"$PORT" -sTCP:LISTEN >/dev/null 2>&1; then
    echo "smoke: port $PORT is already in use" >&2
    exit 1
  fi

  # Empty DATABASE_URL wins over .env so smoke can run without Postgres.
  DATABASE_URL= \
    PRODUCT_NAME="$PRODUCT_NAME" \
    CHECKOUT_URL="$CHECKOUT_URL" \
    SUPPORT_EMAIL="$SUPPORT_EMAIL" \
    DOMAIN="$DOMAIN" \
    PRO_PRICE_EUR="$PRO_PRICE_EUR" \
    LITE_REPO_PUBLIC=false \
    UMAMI_WEBSITE_ID= \
    LEGAL_ENTITY_NAME="$LEGAL_ENTITY_NAME" \
    LEGAL_ADDRESS="$LEGAL_ADDRESS" \
    LEGAL_JURISDICTION="$LEGAL_JURISDICTION" \
    LEGAL_CONTACT_EMAIL="$LEGAL_CONTACT_EMAIL" \
    LEGAL_EFFECTIVE_DATE="$LEGAL_EFFECTIVE_DATE" \
    HTTP_ADDR="$ADDR" \
    "$BIN" >"$LOG" 2>&1 &
  PID=$!

  ready=0
  for _ in $(seq 1 50); do
    if smoke_curl -fsS "$BASE/healthz" >/dev/null 2>&1; then
      ready=1
      break
    fi
    if ! kill -0 "$PID" 2>/dev/null; then
      echo "smoke: server exited before becoming ready" >&2
      cat "$LOG" >&2
      exit 1
    fi
    sleep 0.1
  done

  if [[ "$ready" -ne 1 ]]; then
    echo "smoke: server did not become ready on $BASE" >&2
    cat "$LOG" >&2
    exit 1
  fi
else
  if ! smoke_curl -fsS "$BASE/healthz" >/dev/null 2>&1; then
    echo "smoke: SMOKE_BASE_URL $BASE is not reachable" >&2
    exit 1
  fi
fi

health_body="$(smoke_curl -fsS -D - "$BASE/healthz" -o /tmp/gosprig-smoke-health.json)"
health_code="$(printf '%s' "$health_body" | awk 'BEGIN{code=0} /^HTTP/{code=$2} END{print code}')"
if [[ "$health_code" != "200" ]]; then
  echo "smoke: GET /healthz status $health_code, want 200" >&2
  exit 1
fi
if ! grep -q 'application/json' <<<"$health_body"; then
  echo "smoke: GET /healthz missing application/json content-type" >&2
  exit 1
fi
if ! grep -q '"status":"ok"' /tmp/gosprig-smoke-health.json && ! grep -q '"status": "ok"' /tmp/gosprig-smoke-health.json; then
  echo "smoke: GET /healthz body is not {\"status\":\"ok\"}: $(cat /tmp/gosprig-smoke-health.json)" >&2
  exit 1
fi

# If PUBLIC_URL canonicalizes another host, keep smoke usable:
# loopback + production env stays on BASE with Host set to the canonical host;
# a public non-canonical origin is checked for the 301, then pages are read from PUBLIC_URL.
ORIGINAL_BASE="$BASE"
home_headers="$(smoke_curl -sS -D - -o /dev/null "$BASE/")"
home_code="$(printf '%s' "$home_headers" | awk 'BEGIN{code=0} /^HTTP/{code=$2} END{print code}')"
if [[ "$home_code" == "301" ]]; then
  location="$(printf '%s' "$home_headers" | awk 'BEGIN{IGNORECASE=1} /^Location:/{sub(/\r$/,""); print $2; exit}')"
  if [[ -z "$location" ]]; then
    echo "smoke: GET / returned 301 without Location" >&2
    exit 1
  fi
  canon_origin="${location%%\?*}"
  canon_origin="${canon_origin%/}"
  if [[ "$location" != /* && "$location" != http://* && "$location" != https://* ]]; then
    echo "smoke: redirect Location is not an absolute URL or path: $location" >&2
    exit 1
  fi
  if is_loopback_base "$BASE"; then
    CURL_HOST="$(base_host "$location")"
    if [[ -z "$CURL_HOST" ]]; then
      echo "smoke: could not read canonical host from $location" >&2
      exit 1
    fi
  else
    BASE="${location%%\?*}"
    BASE="${BASE%/}"
    # Location for / is PUBLIC_URL/; strip the trailing slash for BASE joins.
    if [[ "$BASE" == */ ]]; then
      BASE="${BASE%/}"
    fi
    # location is https://gosprig.dev/ so BASE becomes https://gosprig.dev
    BASE="$(printf '%s' "$location" | sed -E 's#(https?://[^/]+)/?.*#\1#')"
  fi
  health_after="$(smoke_curl -sS -o /dev/null -w '%{http_code}' "$ORIGINAL_BASE/healthz")"
  if [[ "$health_after" != "200" ]]; then
    echo "smoke: GET /healthz on the original host status $health_after, want 200" >&2
    exit 1
  fi
fi

landing="$(smoke_curl -fsS "$BASE/")"
if [[ "$REMOTE" -eq 0 ]]; then
  for want in "$PRODUCT_NAME" "$CHECKOUT_URL" "$SUPPORT_EMAIL" "$DOMAIN" "Privacy Policy" "Your Privacy Choices / Cookie Settings" "Accept all" "Reject non-essential" "Customize"; do
    if ! grep -Fq "$want" <<<"$landing"; then
      echo "smoke: landing page missing env value: $want" >&2
      exit 1
    fi
  done
else
  for want in "Privacy Policy" "Your Privacy Choices / Cookie Settings" "Accept all" "Reject non-essential" "Customize"; do
    if ! grep -Fq "$want" <<<"$landing"; then
      echo "smoke: landing page missing: $want" >&2
      exit 1
    fi
  done
  if [[ -n "${SMOKE_PRODUCT_NAME:-}" ]] && ! grep -Fq "$SMOKE_PRODUCT_NAME" <<<"$landing"; then
    echo "smoke: landing page missing env value: $SMOKE_PRODUCT_NAME" >&2
    exit 1
  fi
  canon="$(printf '%s' "$landing" | sed -n 's/.*rel="canonical" href="\([^"]*\)".*/\1/p' | head -n1)"
  if [[ -n "$canon" ]]; then
    ORIGIN="${canon%/}"
  fi
fi
if ! grep -Fq 'data-analytics-allowed="false"' <<<"$landing"; then
  echo "smoke: landing should keep analytics off before consent" >&2
  exit 1
fi
if [[ "$REMOTE" -eq 0 ]]; then
  if ! grep -Fq "rel=\"canonical\" href=\"${ORIGIN}/\"" <<<"$landing"; then
    echo "smoke: landing canonical is not ${ORIGIN}/" >&2
    exit 1
  fi
  if ! grep -Fq "${PRODUCT_NAME}: Go SaaS starter kit (templ + HTMX)" <<<"$landing"; then
    echo "smoke: landing title missing brand and keyword" >&2
    exit 1
  fi
  if ! grep -Fq "€${PRO_PRICE_EUR} + VAT" <<<"$landing"; then
    echo "smoke: landing missing configured Pro price with VAT" >&2
    exit 1
  fi
  if ! grep -Fq "Buy ${PRODUCT_NAME} Pro, €${PRO_PRICE_EUR} + VAT" <<<"$landing"; then
    echo "smoke: landing missing buy CTA" >&2
    exit 1
  fi
  if ! grep -Fq 'data-umami-event="buy-pro-click"' <<<"$landing"; then
    echo "smoke: landing missing buy-pro-click Umami event" >&2
    exit 1
  fi
  if ! grep -Fq 'data-umami-event-location="pricing"' <<<"$landing"; then
    echo "smoke: landing missing pricing Umami event location" >&2
    exit 1
  fi
  if ! grep -Fq "\"price\":\"${PRO_PRICE_EUR}\"" <<<"$landing"; then
    echo "smoke: JSON-LD missing configured Pro price" >&2
    exit 1
  fi
  if ! grep -Fq '"valueAddedTaxIncluded":false' <<<"$landing"; then
    echo "smoke: JSON-LD missing valueAddedTaxIncluded=false" >&2
    exit 1
  fi
  if grep -Fq "cloud.umami.is/script.js" <<<"$landing"; then
    echo "smoke: landing loaded Umami while UMAMI_WEBSITE_ID is unset" >&2
    exit 1
  fi
  landing_headers="$(smoke_curl -sS -D - -o /dev/null "$BASE/")"
  if grep -qi '^Content-Security-Policy:' <<<"$landing_headers"; then
    echo "smoke: CSP changed while UMAMI_WEBSITE_ID is unset" >&2
    exit 1
  fi
fi
if grep -Fq '<h2 id="consent-title"' <<<"$landing"; then
  echo "smoke: consent banner still uses a phantom h2" >&2
  exit 1
fi
if ! grep -Fq 'name="twitter:card" content="summary_large_image"' <<<"$landing"; then
  echo "smoke: landing missing twitter card" >&2
  exit 1
fi
if ! grep -Fq '"@type":"FAQPage"' <<<"$landing"; then
  echo "smoke: landing missing FAQPage JSON-LD" >&2
  exit 1
fi
if ! grep -Fq 'property="og:image:type" content="image/png"' <<<"$landing"; then
  echo "smoke: landing missing og:image:type" >&2
  exit 1
fi
if ! grep -Fq 'property="og:site_name"' <<<"$landing"; then
  echo "smoke: landing missing og:site_name" >&2
  exit 1
fi

for path in /privacy /terms /cookies; do
  page="$(smoke_curl -fsS "$BASE$path")"
  if [[ "$REMOTE" -eq 0 ]]; then
    if ! grep -Fq "rel=\"canonical\" href=\"${ORIGIN}${path}\"" <<<"$page"; then
      echo "smoke: GET $path canonical is not ${ORIGIN}${path}" >&2
      exit 1
    fi
  fi
  for want in '<header class="sticky top-0' 'href="/" class="flex items-center gap-2 font-semibold tracking-tight"' 'aria-label="Site"' 'href="/#pricing"' 'href="/#faq"' 'Back to home'; do
    if ! grep -Fq "$want" <<<"$page"; then
      echo "smoke: GET $path missing navigation: $want" >&2
      exit 1
    fi
  done
  if [[ "$REMOTE" -eq 0 ]] && ! grep -Fq "$CHECKOUT_URL" <<<"$page"; then
    echo "smoke: GET $path missing navigation: $CHECKOUT_URL" >&2
    exit 1
  fi
done
cookies_saved="$(smoke_curl -fsS "$BASE/cookies?saved=1")"
if [[ "$REMOTE" -eq 0 ]]; then
  if ! grep -Fq "rel=\"canonical\" href=\"${ORIGIN}/cookies\"" <<<"$cookies_saved"; then
    echo "smoke: /cookies?saved=1 should canonicalize to /cookies" >&2
    exit 1
  fi
fi

if [[ "$REMOTE" -eq 1 ]]; then
  assert_no_localhost() {
    local label="$1"
    local value="$2"
    if grep -qi 'localhost' <<<"$value"; then
      echo "smoke: $label contains localhost: $value" >&2
      exit 1
    fi
  }
  canon="$(printf '%s' "$landing" | sed -n 's/.*rel="canonical" href="\([^"]*\)".*/\1/p' | head -n1)"
  og_url="$(printf '%s' "$landing" | sed -n 's/.*property="og:url" content="\([^"]*\)".*/\1/p' | head -n1)"
  og_image="$(printf '%s' "$landing" | sed -n 's/.*property="og:image" content="\([^"]*\)".*/\1/p' | head -n1)"
  if [[ -z "$canon" || -z "$og_url" || -z "$og_image" ]]; then
    echo "smoke: landing missing canonical, og:url, or og:image" >&2
    exit 1
  fi
  assert_no_localhost "canonical" "$canon"
  assert_no_localhost "og:url" "$og_url"
  assert_no_localhost "og:image" "$og_image"
  for path in /privacy /terms /cookies; do
    page="$(smoke_curl -fsS "$BASE$path")"
    page_canon="$(printf '%s' "$page" | sed -n 's/.*rel="canonical" href="\([^"]*\)".*/\1/p' | head -n1)"
    page_og="$(printf '%s' "$page" | sed -n 's/.*property="og:url" content="\([^"]*\)".*/\1/p' | head -n1)"
    page_og_image="$(printf '%s' "$page" | sed -n 's/.*property="og:image" content="\([^"]*\)".*/\1/p' | head -n1)"
    assert_no_localhost "$path canonical" "$page_canon"
    assert_no_localhost "$path og:url" "$page_og"
    assert_no_localhost "$path og:image" "$page_og_image"
  done
fi

robots_headers="$(smoke_curl -fsS -D - "$BASE/robots.txt" -o /tmp/gosprig-smoke-robots.txt)"
if ! grep -qi 'content-type: text/plain; charset=utf-8' <<<"$robots_headers"; then
  echo "smoke: GET /robots.txt missing text/plain; charset=utf-8" >&2
  exit 1
fi
for want in "User-agent: GPTBot" "User-agent: OAI-SearchBot" "User-agent: ChatGPT-User" "User-agent: ClaudeBot" "User-agent: PerplexityBot" "User-agent: Google-Extended" "User-agent: *" "Sitemap: ${ORIGIN}/sitemap.xml"; do
  if [[ "$REMOTE" -eq 1 && "$want" == Sitemap:* ]]; then
    if ! grep -Fq "Sitemap:" /tmp/gosprig-smoke-robots.txt; then
      echo "smoke: /robots.txt missing Sitemap" >&2
      exit 1
    fi
    continue
  fi
  if ! grep -Fq "$want" /tmp/gosprig-smoke-robots.txt; then
    echo "smoke: /robots.txt missing $want" >&2
    exit 1
  fi
done

sitemap_headers="$(smoke_curl -fsS -D - "$BASE/sitemap.xml" -o /tmp/gosprig-smoke-sitemap.xml)"
if ! grep -qi 'content-type: application/xml; charset=utf-8' <<<"$sitemap_headers"; then
  echo "smoke: GET /sitemap.xml missing application/xml; charset=utf-8" >&2
  exit 1
fi
if [[ "$REMOTE" -eq 1 ]]; then
  sitemap_locs="$(sed -n 's/.*<loc>\([^<]*\)<\/loc>.*/\1/p' /tmp/gosprig-smoke-sitemap.xml)"
  if [[ -z "$sitemap_locs" ]]; then
    echo "smoke: /sitemap.xml has no loc URLs" >&2
    exit 1
  fi
  while IFS= read -r loc; do
    [[ -z "$loc" ]] && continue
    if grep -qi 'localhost' <<<"$loc"; then
      echo "smoke: sitemap URL contains localhost: $loc" >&2
      exit 1
    fi
  done <<<"$sitemap_locs"
  robots_sitemap="$(sed -n 's/^Sitemap:[[:space:]]*//p' /tmp/gosprig-smoke-robots.txt | head -n1)"
  if grep -qi 'localhost' <<<"$robots_sitemap"; then
    echo "smoke: robots Sitemap URL contains localhost: $robots_sitemap" >&2
    exit 1
  fi
fi
if [[ "$REMOTE" -eq 0 ]]; then
  for want in "${ORIGIN}/" "${ORIGIN}/privacy" "${ORIGIN}/terms" "${ORIGIN}/cookies"; do
    if ! grep -Fq "$want" /tmp/gosprig-smoke-sitemap.xml; then
      echo "smoke: /sitemap.xml missing $want" >&2
      exit 1
    fi
  done
fi
if grep -Fq "/thanks" /tmp/gosprig-smoke-sitemap.xml; then
  echo "smoke: /sitemap.xml must not include /thanks" >&2
  exit 1
fi

thanks_headers="$(mktemp -t gosprig-smoke-thanks.XXXXXX)"
thanks_body="$(smoke_curl -sS -D "$thanks_headers" "$BASE/thanks?checkout_id=smoke-checkout-id")"
thanks_code="$(awk 'BEGIN{code=0} /^HTTP/{code=$2} END{print code}' "$thanks_headers")"
rm -f "$thanks_headers"
if [[ "$thanks_code" != "200" ]]; then
  echo "smoke: GET /thanks status $thanks_code, want 200" >&2
  exit 1
fi
if ! grep -Fq 'name="robots" content="noindex"' <<<"$thanks_body"; then
  echo "smoke: GET /thanks missing noindex" >&2
  exit 1
fi
if grep -Fq "smoke-checkout-id" <<<"$thanks_body"; then
  echo "smoke: GET /thanks echoed checkout_id" >&2
  exit 1
fi
if ! grep -Fq "Thanks for buying" <<<"$thanks_body"; then
  echo "smoke: GET /thanks missing thank-you copy" >&2
  exit 1
fi
if ! grep -Fq "Check your email for the Polar receipt and download access." <<<"$thanks_body"; then
  echo "smoke: GET /thanks missing the email-check paragraph" >&2
  exit 1
fi
if grep -Eq 'Thanks for buying .+ Pro\. Check your email' <<<"$thanks_body"; then
  echo "smoke: GET /thanks repeats the thank-you sentence after the heading" >&2
  exit 1
fi
if grep -Fq "Join the Pro waitlist" <<<"$thanks_body"; then
  echo "smoke: GET /thanks still shows the waitlist CTA" >&2
  exit 1
fi
if ! grep -Fq "Polar customer portal" <<<"$thanks_body"; then
  echo "smoke: GET /thanks missing Polar customer portal link" >&2
  exit 1
fi
if ! grep -Fq "Customer portal" <<<"$thanks_body"; then
  echo "smoke: GET /thanks header missing Customer portal" >&2
  exit 1
fi
if ! grep -Fq "DATABASE_URL" <<<"$thanks_body"; then
  echo "smoke: GET /thanks quickstart missing DATABASE_URL note" >&2
  exit 1
fi

for path in /llms.txt /llms-full.txt; do
  llms_headers="$(smoke_curl -fsS -D - "$BASE$path" -o /tmp/gosprig-smoke-llms.txt)"
  if ! grep -qi 'content-type: text/plain; charset=utf-8' <<<"$llms_headers"; then
    echo "smoke: GET $path missing text/plain; charset=utf-8" >&2
    exit 1
  fi
  if [[ "$REMOTE" -eq 0 ]]; then
    for want in "$PRODUCT_NAME" "Go SaaS starter kit" "https://smoke.test" "$CHECKOUT_URL" "€${PRO_PRICE_EUR} + VAT" "Lite source: not public yet" "Landing, legal pages (/privacy, /terms, /cookies), 404, and healthcheck" "[Home](https://smoke.test/)"; do
      if ! grep -Fq "$want" /tmp/gosprig-smoke-llms.txt; then
        echo "smoke: $path missing $want" >&2
        exit 1
      fi
    done
    if grep -Fq "cp .env.example .env && make dev" /tmp/gosprig-smoke-llms.txt; then
      echo "smoke: $path must not publish Lite setup commands while LITE_REPO_PUBLIC=false" >&2
      exit 1
    fi
    if ! grep -Eq '\[[^]]+\]\(https?://[^)]+\)' /tmp/gosprig-smoke-llms.txt; then
      echo "smoke: $path missing Markdown links" >&2
      exit 1
    fi
    if grep -Fq "https://github.com/Diiplexus/gosprig" /tmp/gosprig-smoke-llms.txt; then
      echo "smoke: $path must not link the Lite repository while LITE_REPO_PUBLIC=false" >&2
      exit 1
    fi
  else
    for want in "Go SaaS starter kit"; do
      if ! grep -Fq "$want" /tmp/gosprig-smoke-llms.txt; then
        echo "smoke: $path missing $want" >&2
        exit 1
      fi
    done
    llms_urls="$(grep -Eo 'https?://[^[:space:]]+' /tmp/gosprig-smoke-llms.txt || true)"
    if grep -qi 'localhost' <<<"$llms_urls"; then
      echo "smoke: $path URL contains localhost" >&2
      grep -i 'localhost' <<<"$llms_urls" >&2 || true
      exit 1
    fi
  fi
done

privacy="$(smoke_curl -fsS "$BASE/privacy")"
if [[ "$REMOTE" -eq 0 ]]; then
  for want in "$LEGAL_ENTITY_NAME" "$LEGAL_ADDRESS" "$LEGAL_CONTACT_EMAIL" "$LEGAL_EFFECTIVE_DATE" "GDPR" "CCPA" "We do not sell or share personal information"; do
    if ! grep -Fq "$want" <<<"$privacy"; then
      echo "smoke: GET /privacy missing $want" >&2
      exit 1
    fi
  done
else
  for want in "GDPR" "CCPA" "We do not sell or share personal information"; do
    if ! grep -Fq "$want" <<<"$privacy"; then
      echo "smoke: GET /privacy missing $want" >&2
      exit 1
    fi
  done
fi

terms="$(smoke_curl -fsS "$BASE/terms")"
if [[ "$REMOTE" -eq 0 ]]; then
  for want in "$LEGAL_ENTITY_NAME" "$LEGAL_JURISDICTION" "$LEGAL_CONTACT_EMAIL" "$LEGAL_EFFECTIVE_DATE"; do
    if ! grep -Fq "$want" <<<"$terms"; then
      echo "smoke: GET /terms missing $want" >&2
      exit 1
    fi
  done
fi

cookies="$(smoke_curl -fsS "$BASE/cookies")"
for want in "consent_prefs" "Strictly necessary" "Optional analytics" "Save preferences"; do
  if ! grep -Fq "$want" <<<"$cookies"; then
    echo "smoke: GET /cookies missing $want" >&2
    exit 1
  fi
done
if [[ "$REMOTE" -eq 0 ]] && ! grep -Fq "$LEGAL_ENTITY_NAME" <<<"$cookies"; then
  echo "smoke: GET /cookies missing $LEGAL_ENTITY_NAME" >&2
  exit 1
fi

# Replay consent_prefs from Set-Cookie even when the cookie is Secure and BASE is HTTP.
# That keeps smoke usable against a local container that uses the production PUBLIC_URL.
consent_cookie_from_headers() {
  awk 'BEGIN{IGNORECASE=1} /^Set-Cookie:[[:space:]]*consent_prefs=/{
    sub(/\r$/, "")
    sub(/^Set-Cookie:[[:space:]]*/, "")
    split($0, parts, ";")
    print parts[1]
    exit
  }'
}

COOKIE_JAR="$(mktemp -t gosprig-smoke-cookies.XXXXXX)"
accept_headers="$(mktemp -t gosprig-smoke-consent.XXXXXX)"
smoke_curl -sS -D "$accept_headers" -o /dev/null \
  -X POST "$BASE/consent" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  --data-urlencode "action=accept" \
  --data-urlencode "redirect=/"
CONSENT_COOKIE="$(consent_cookie_from_headers <"$accept_headers")"
if [[ -z "$CONSENT_COOKIE" ]]; then
  echo "smoke: POST /consent accept did not set consent_prefs" >&2
  cat "$accept_headers" >&2
  rm -f "$accept_headers" "$COOKIE_JAR"
  exit 1
fi
rm -f "$accept_headers"
accepted="$(smoke_curl -fsS -H "Cookie: $CONSENT_COOKIE" "$BASE/")"
if ! grep -Fq 'data-analytics-allowed="true"' <<<"$accepted"; then
  echo "smoke: analytics should be allowed after Accept all" >&2
  rm -f "$COOKIE_JAR"
  exit 1
fi
if grep -Fq "Cookies and privacy choices" <<<"$accepted"; then
  echo "smoke: consent banner still visible after Accept all" >&2
  rm -f "$COOKIE_JAR"
  exit 1
fi

gpc_page="$(smoke_curl -fsS -H "Cookie: $CONSENT_COOKIE" -H "Sec-GPC: 1" "$BASE/")"
if ! grep -Fq 'data-analytics-allowed="false"' <<<"$gpc_page"; then
  echo "smoke: Sec-GPC: 1 should block analytics" >&2
  rm -f "$COOKIE_JAR"
  exit 1
fi

reject_headers="$(mktemp -t gosprig-smoke-reject.XXXXXX)"
smoke_curl -sS -D "$reject_headers" -o /dev/null \
  -X POST "$BASE/consent" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -H "Cookie: $CONSENT_COOKIE" \
  --data-urlencode "action=reject" \
  --data-urlencode "redirect=/"
CONSENT_COOKIE="$(consent_cookie_from_headers <"$reject_headers")"
if [[ -z "$CONSENT_COOKIE" ]]; then
  echo "smoke: POST /consent reject did not set consent_prefs" >&2
  cat "$reject_headers" >&2
  rm -f "$reject_headers" "$COOKIE_JAR"
  exit 1
fi
rm -f "$reject_headers"
rejected="$(smoke_curl -fsS -H "Cookie: $CONSENT_COOKIE" "$BASE/")"
if ! grep -Fq 'data-analytics-allowed="false"' <<<"$rejected"; then
  echo "smoke: analytics should stay off after Reject non-essential" >&2
  rm -f "$COOKIE_JAR"
  exit 1
fi
rm -f "$COOKIE_JAR"

not_found_headers="$(mktemp -t gosprig-smoke-404.XXXXXX)"
not_found_body="$(smoke_curl -sS -D "$not_found_headers" "$BASE/this-route-does-not-exist")"
not_found_code="$(awk 'BEGIN{code=0} /^HTTP/{code=$2} END{print code}' "$not_found_headers")"
rm -f "$not_found_headers"
if [[ "$not_found_code" != "404" ]]; then
  echo "smoke: unknown route status $not_found_code, want 404" >&2
  exit 1
fi
if ! grep -Fq "This page is not in the mux." <<<"$not_found_body"; then
  echo "smoke: unknown route did not render the styled 404 page" >&2
  exit 1
fi
if ! grep -Fq 'name="robots" content="noindex"' <<<"$not_found_body"; then
  echo "smoke: 404 missing noindex" >&2
  exit 1
fi
if grep -Fq 'rel="canonical"' <<<"$not_found_body"; then
  echo "smoke: 404 must omit canonical" >&2
  exit 1
fi
if ! grep -Fq 'href="/" class="flex items-center gap-2 font-semibold tracking-tight"' <<<"$not_found_body"; then
  echo "smoke: 404 missing brand home link" >&2
  exit 1
fi

if ! grep -Fq 'rel="icon" href="/favicon.ico"' <<<"$landing"; then
  echo "smoke: landing missing favicon link" >&2
  exit 1
fi
if ! grep -Fq "Go SaaS starter kit" <<<"$landing"; then
  echo "smoke: landing missing Go SaaS starter kit keyword" >&2
  exit 1
fi
if grep -Fq "customizable starting template" <<<"$landing"; then
  echo "smoke: landing rendered the legal template notice" >&2
  exit 1
fi
if grep -Fq "branch on top" <<<"$landing" || grep -Fq '`pro` branch' <<<"$landing"; then
  echo "smoke: landing still describes Pro as a branch" >&2
  exit 1
fi
if [[ "$REMOTE" -eq 0 ]]; then
  if ! grep -Fq "The Lite source code is not public yet." <<<"$landing"; then
    echo "smoke: landing should say the Lite source is not public yet" >&2
    exit 1
  fi
  if grep -Fq "git clone" <<<"$landing" || grep -Fq "Clone Lite free" <<<"$landing"; then
    echo "smoke: landing implies Lite can be cloned while LITE_REPO_PUBLIC=false" >&2
    exit 1
  fi
  if ! grep -Fq "Pro features" <<<"$landing"; then
    echo "smoke: landing missing Pro features label" >&2
    exit 1
  fi
fi

for path in /privacy /terms /cookies; do
  page="$(smoke_curl -fsS "$BASE$path")"
  if grep -Fq "customizable starting template" <<<"$page"; then
    echo "smoke: GET $path rendered the legal template notice" >&2
    exit 1
  fi
  if ! grep -Fq 'rel="icon" href="/favicon.ico"' <<<"$page"; then
    echo "smoke: GET $path missing favicon link" >&2
    exit 1
  fi
done
if ! grep -Fq "Lite source code is governed by its MIT license." <<<"$terms"; then
  echo "smoke: GET /terms missing Lite MIT license sentence" >&2
  exit 1
fi

favicon_headers="$(smoke_curl -sS -D - -o /tmp/gosprig-smoke-favicon.ico "$BASE/favicon.ico")"
favicon_code="$(printf '%s' "$favicon_headers" | awk 'BEGIN{code=0} /^HTTP/{code=$2} END{print code}')"
if [[ "$favicon_code" != "200" ]]; then
  echo "smoke: GET /favicon.ico status $favicon_code, want 200" >&2
  exit 1
fi
if ! grep -qi '^Cache-Control:' <<<"$favicon_headers"; then
  echo "smoke: GET /favicon.ico missing Cache-Control" >&2
  exit 1
fi

static_dir_code="$(smoke_curl -sS -o /dev/null -w '%{http_code}' "$BASE/static/")"
if [[ "$static_dir_code" != "404" ]]; then
  echo "smoke: GET /static/ status $static_dir_code, want 404" >&2
  exit 1
fi
css_headers="$(smoke_curl -sS -D - -o /dev/null "$BASE/static/css/app.css")"
if ! grep -qi '^Cache-Control:' <<<"$css_headers"; then
  echo "smoke: GET /static/css/app.css missing Cache-Control" >&2
  exit 1
fi

if [[ "$REMOTE" -eq 0 ]]; then
  kill -TERM "$PID"
  wait "$PID"
  status=$?
  PID=""
  if [[ "$status" -ne 0 ]]; then
    echo "smoke: server did not shut down cleanly (exit $status)" >&2
    cat "$LOG" >&2
    exit 1
  fi

  UMAMI_PORT=$((PORT + 1))
  UMAMI_ADDR="127.0.0.1:${UMAMI_PORT}"
  UMAMI_BASE="http://${UMAMI_ADDR}"
  UMAMI_LOG="$(mktemp -t gosprig-smoke-umami.XXXXXX)"
  UMAMI_ID="0190e2fa-e480-4f3f-a044-1f13dda897fc"
  DATABASE_URL= \
    PRODUCT_NAME="$PRODUCT_NAME" \
    CHECKOUT_URL="$CHECKOUT_URL" \
    SUPPORT_EMAIL="$SUPPORT_EMAIL" \
    DOMAIN="$DOMAIN" \
    PRO_PRICE_EUR="$PRO_PRICE_EUR" \
    LITE_REPO_PUBLIC=false \
    UMAMI_WEBSITE_ID="$UMAMI_ID" \
    HTTP_ADDR="$UMAMI_ADDR" \
    "$BIN" >"$UMAMI_LOG" 2>&1 &
  UMAMI_PID=$!
  umami_ready=0
  for _ in $(seq 1 50); do
    if curl -fsS "$UMAMI_BASE/healthz" >/dev/null 2>&1; then
      umami_ready=1
      break
    fi
    if ! kill -0 "$UMAMI_PID" 2>/dev/null; then
      echo "smoke: Umami server exited before becoming ready" >&2
      cat "$UMAMI_LOG" >&2
      rm -f "$UMAMI_LOG"
      exit 1
    fi
    sleep 0.1
  done
  if [[ "$umami_ready" -ne 1 ]]; then
    echo "smoke: Umami server did not become ready on $UMAMI_BASE" >&2
    cat "$UMAMI_LOG" >&2
    kill -TERM "$UMAMI_PID" 2>/dev/null || true
    rm -f "$UMAMI_LOG"
    exit 1
  fi
  umami_landing="$(curl -fsS "$UMAMI_BASE/")"
  if ! grep -Fq "The site sets no analytics cookies." <<<"$umami_landing"; then
    echo "smoke: Umami banner missing no-analytics-cookies sentence" >&2
    kill -TERM "$UMAMI_PID" 2>/dev/null || true
    rm -f "$UMAMI_LOG"
    exit 1
  fi
  if grep -Fq "Optional analytics stay off unless you allow them." <<<"$umami_landing"; then
    echo "smoke: Umami banner still says optional analytics stay off until allowed" >&2
    kill -TERM "$UMAMI_PID" 2>/dev/null || true
    rm -f "$UMAMI_LOG"
    exit 1
  fi
  if ! grep -Fq "https://cloud.umami.is/script.js" <<<"$umami_landing"; then
    echo "smoke: Umami landing missing cloud.umami.is script" >&2
    kill -TERM "$UMAMI_PID" 2>/dev/null || true
    rm -f "$UMAMI_LOG"
    exit 1
  fi
  if ! grep -Fq "data-website-id=\"${UMAMI_ID}\"" <<<"$umami_landing"; then
    echo "smoke: Umami landing missing data-website-id" >&2
    kill -TERM "$UMAMI_PID" 2>/dev/null || true
    rm -f "$UMAMI_LOG"
    exit 1
  fi
  if ! grep -Fq 'data-do-not-track="true"' <<<"$umami_landing"; then
    echo "smoke: Umami landing missing data-do-not-track" >&2
    kill -TERM "$UMAMI_PID" 2>/dev/null || true
    rm -f "$UMAMI_LOG"
    exit 1
  fi
  umami_gpc="$(curl -fsS -H "Sec-GPC: 1" "$UMAMI_BASE/")"
  if grep -Fq "cloud.umami.is/script.js" <<<"$umami_gpc"; then
    echo "smoke: Umami script rendered with Sec-GPC: 1" >&2
    kill -TERM "$UMAMI_PID" 2>/dev/null || true
    rm -f "$UMAMI_LOG"
    exit 1
  fi
  kill -TERM "$UMAMI_PID"
  wait "$UMAMI_PID"
  umami_status=$?
  rm -f "$UMAMI_LOG"
  if [[ "$umami_status" -ne 0 ]]; then
    echo "smoke: Umami server did not shut down cleanly (exit $umami_status)" >&2
    exit 1
  fi

  WAITLIST_PORT=$((PORT + 2))
  WAITLIST_ADDR="127.0.0.1:${WAITLIST_PORT}"
  WAITLIST_BASE="http://${WAITLIST_ADDR}"
  WAITLIST_LOG="$(mktemp -t gosprig-smoke-waitlist.XXXXXX)"
  DATABASE_URL= \
    PRODUCT_NAME="$PRODUCT_NAME" \
    CHECKOUT_URL= \
    SUPPORT_EMAIL="$SUPPORT_EMAIL" \
    DOMAIN="$DOMAIN" \
    PRO_PRICE_EUR="$PRO_PRICE_EUR" \
    LITE_REPO_PUBLIC=true \
    UMAMI_WEBSITE_ID= \
    HTTP_ADDR="$WAITLIST_ADDR" \
    "$BIN" >"$WAITLIST_LOG" 2>&1 &
  WAITLIST_PID=$!
  waitlist_ready=0
  for _ in $(seq 1 50); do
    if curl -fsS "$WAITLIST_BASE/healthz" >/dev/null 2>&1; then
      waitlist_ready=1
      break
    fi
    if ! kill -0 "$WAITLIST_PID" 2>/dev/null; then
      echo "smoke: waitlist server exited before becoming ready" >&2
      cat "$WAITLIST_LOG" >&2
      rm -f "$WAITLIST_LOG"
      exit 1
    fi
    sleep 0.1
  done
  if [[ "$waitlist_ready" -ne 1 ]]; then
    echo "smoke: waitlist server did not become ready on $WAITLIST_BASE" >&2
    cat "$WAITLIST_LOG" >&2
    kill -TERM "$WAITLIST_PID" 2>/dev/null || true
    rm -f "$WAITLIST_LOG"
    exit 1
  fi
  waitlist_landing="$(curl -fsS "$WAITLIST_BASE/")"
  if ! grep -Fq 'data-umami-event="waitlist-click"' <<<"$waitlist_landing"; then
    echo "smoke: waitlist landing missing waitlist-click Umami event" >&2
    kill -TERM "$WAITLIST_PID" 2>/dev/null || true
    rm -f "$WAITLIST_LOG"
    exit 1
  fi
  if ! grep -Fq 'data-umami-event="github-lite-click"' <<<"$waitlist_landing"; then
    echo "smoke: public landing missing github-lite-click Umami event" >&2
    kill -TERM "$WAITLIST_PID" 2>/dev/null || true
    rm -f "$WAITLIST_LOG"
    exit 1
  fi
  waitlist_thanks="$(curl -fsS "$WAITLIST_BASE/thanks")"
  if grep -Fq "Join the Pro waitlist" <<<"$waitlist_thanks"; then
    echo "smoke: waitlist /thanks still shows the waitlist CTA" >&2
    kill -TERM "$WAITLIST_PID" 2>/dev/null || true
    rm -f "$WAITLIST_LOG"
    exit 1
  fi
  kill -TERM "$WAITLIST_PID"
  wait "$WAITLIST_PID"
  waitlist_status=$?
  rm -f "$WAITLIST_LOG"
  if [[ "$waitlist_status" -ne 0 ]]; then
    echo "smoke: waitlist server did not shut down cleanly (exit $waitlist_status)" >&2
    exit 1
  fi
fi

echo "smoke: ok (healthz, landing env copy, legal pages with site nav, /thanks, consent accept/reject, GPC, canonicals, robots/sitemap/llms, Umami off/on/GPC, styled 404, brand scan, no localhost SEO URLs)"
