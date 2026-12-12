#!/usr/bin/env bash
# Checks the live site against ADR seo: every sitemap URL, redirects, the 404 page, release notes'
# noindex, the IndexNow key, llms.txt, and the free checkers' API. Prints one line per check and FAIL lines
# for what broke; exits 1 if anything did. Usage: scripts/seo-check.sh [base URL]
set -uo pipefail
base="${1:-https://checkmeup.net}"
fails=0
fail() { echo "FAIL $*"; fails=$((fails + 1)); }
# Whether text $1 contains $2. Not `| grep -q`: it exits at the first match, and under pipefail the
# writer's broken pipe then fails the pipeline although the text is there.
has() { [[ "$1" == *"$2"* ]]; }
code() { curl -s -o /dev/null -w '%{http_code}' "$@"; }

has $'\n'"$(curl -s "$base/robots.txt")" $'\n'"Sitemap: $base/sitemap.xml" || fail "robots.txt has no Sitemap line"

urls=$(curl -s "$base/sitemap.xml" | grep -o '<loc>[^<]*' | sed 's/<loc>//')
n=0
for u in $urls; do
  n=$((n + 1))
  page=$(curl -s -w '\n%{http_code}' "$u")
  status=$(echo "$page" | tail -1)
  canon=$(echo "$page" | grep -o '<link rel="canonical" href="[^"]*' | sed 's/.*href="//')
  h1=$(echo "$page" | grep -c '<h1')
  og=$(echo "$page" | grep -o 'property="og:image" content="[^"]*' | sed 's/.*content="//')
  [ "$status" = 200 ] || fail "$u answers $status"
  [ "$canon" = "$u" ] || fail "$u has canonical '$canon'"
  [ "$h1" = 1 ] || fail "$u has $h1 <h1> lines"
  has "$page" '<meta name="robots" content="noindex' && fail "$u in the sitemap is noindex"
  [ -n "$og" ] && [ "$(code "$og")" = 200 ] || fail "$u social image '$og' doesn't load"
done
echo "sitemap: $n URLs checked"

loc=$(curl -s -o /dev/null -w '%{http_code} %{redirect_url}' "$base/pricing/?a=1")
[ "$loc" = "301 $base/pricing?a=1" ] || fail "trailing slash gives '$loc'"
host=${base#https://}
loc=$(curl -s -o /dev/null -w '%{http_code} %{redirect_url}' "http://$host/pricing")
[ "$loc" = "301 $base/pricing" ] || fail "http gives '$loc'"
loc=$(curl -s -o /dev/null -w '%{http_code} %{redirect_url}' "https://www.$host/pricing")
[ "$loc" = "301 $base/pricing" ] || fail "www gives '$loc'"
echo "redirects: checked"

page=$(curl -s -w '\n%{http_code}' "$base/no-such-page-seo-check")
[ "$(echo "$page" | tail -1)" = 404 ] || fail "a missing page doesn't answer 404"
has "$page" '<meta name="robots" content="noindex' || fail "the 404 page isn't noindex"

note=$(curl -s "$base/changelog" | grep -o 'href="/blog/v[^"#]*' | head -1 | sed 's/href="//')
if [ -z "$note" ]; then
  fail "/changelog links no release note"
else
  has "$(curl -s "$base$note")" '<meta name="robots" content="noindex, follow' || fail "release note $note isn't noindex, follow"
fi

key=$(find "$(dirname "$0")/../apps/web/public" -maxdepth 1 -name '*.txt' ! -name robots.txt -exec basename {} \; | head -1)
[ -n "$key" ] && [ "$(code "$base/$key")" = 200 ] || fail "IndexNow key file '$key' doesn't load"
has "$(curl -s "$base/llms.txt")" "](${base}/pricing): " || fail "llms.txt doesn't list /pricing"
has "$(curl -s "$base/.well-known/mcp-registry-auth")" "v=MCPv1; k=ed25519; p=" || fail "the MCP Registry's domain proof doesn't load"

[ "$(code "$base/api/v1/tools/domain?domain=example.com")" = 200 ] || fail "domain checker API"
[ "$(code "$base/api/v1/tools/ssl?host=${host}")" = 200 ] || fail "SSL checker API"
[ "$(code -X POST "$base/api/v1/hit")" = 204 ] || fail "/api/v1/hit doesn't answer 204"
echo "404, release notes, IndexNow key, llms.txt, MCP Registry proof, checker API: checked"

if [ "$fails" -gt 0 ]; then
  echo "$fails checks failed"
  exit 1
fi
echo "all checks passed"
