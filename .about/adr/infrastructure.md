# Hosting, deploys and versioning

Date: 2026-12-12

Production is one Hetzner CX23 VPS. Kamal 2 deploys the single Docker image (frontend and backend built together) with zero-downtime swaps; kamal-proxy terminates TLS with Let's Encrypt. Its own HTTPS redirect is off (`ssl_redirect: false`): it keeps the host, so `http://www.` took two hops to the canonical URL, and Kamal can't set kamal-proxy's canonical host yet (basecamp/kamal#1941). The app sends plain HTTP and `www.` to `https://checkmeup.net` in one 301 instead, reading the scheme from the `X-Forwarded-Proto` kamal-proxy sets itself; ACME challenges are still answered by kamal-proxy. PostgreSQL runs as a Kamal accessory container on the same host; the app reaches it as `checkmeup-db` on the `kamal` Docker network. Images go to `ghcr.io/checkmeup/checkmeup`.

Merging to `main` deploys: after CI passes on `main`, `.github/workflows/release.yml` runs semantic-release, which reads the Conventional Commits since the last tag and creates a tag and a GitHub release (the GitHub Releases page is the changelog; no `CHANGELOG.md`, no version in `package.json`), then runs `kamal deploy` with the secrets held in GitHub. Running a deploy by hand is the operator's break-glass path only. Every build stamps its version from `git describe --tags --always --dirty` into the Go binary and the Vite build; the API reports it on `/api/v1/health`.

kamal-proxy sends traffic to a new container only once `GET /up` answers 200, so `/up` is a real route on the same handler as `/api/v1/health`, database ping included: a deploy waits for a working app, not just for static files. The same check fails once the worker has finished no tick for 2 minutes (PRD alert-delivery), which an external uptime service watching `/api/v1/health` reports to the operator; a process counts as fresh for its first 2 minutes, so this never holds up a deploy. Until 2026-10-14 `/up` had no route and passed only because the SPA fallback answered every path with 200. Once unknown paths got a 404 (ADR seo), deploys failed that check until `/up` got its route. Any path the server has to answer outside the web app's routes needs a route of its own.

The API process stops on SIGTERM, which is how Kamal stops the old container: it stops accepting connections and waits up to 10 seconds for requests in flight, then up to 15 seconds for the worker's tick and the alerts still being sent, inside the 30 seconds Kamal allows before SIGKILL. Until 2026-11-05 the process had no SIGTERM handler, so Go's runtime exited at once, cutting off requests, checks and alerts in flight.

A new container applies the pending migrations at start, while the old one still serves requests and its worker may still tick, and `kamal rollback` brings back the previous image without undoing them. So every migration keeps the release before it working on the new schema:

- It drops or renames nothing that release uses. Removing takes at least two releases, the first to stop using it, a later one to drop it; renaming is adding the new name, moving to it, then dropping the old. Once dropped, rolling back past the release that stopped using it breaks.
- A new column the old code doesn't write is nullable or has a default, and a new constraint holds for everything the old code writes.
- An existing column keeps its type and meaning, or the old code still reads the new one right: migration 048 kept `alerted_30d`'s name for "the first threshold warned", which is what it meant to every monitor then.
- It holds no long lock on a table the old code uses: an index on a large table is built `CONCURRENTLY`, in a migration marked `-- +goose NO TRANSACTION`.

No CDN or WAF sits in front of kamal-proxy for now. With a handful of visitors a day there is nothing yet worth the cost of one: a proxy in front would have to be trusted for real client IPs, or every per-IP rate limit (ADR limits) collapses into one bucket.

## Considered options

- Managed platforms (ECS/Fargate, Cloud Run, Fly.io, Render): $20–50+ a month against about €6, for redundancy the product doesn't need yet.
- Traefik as the proxy: Kamal 2 ships kamal-proxy.
- A CDN/WAF such as Cloudflare in front of the VPS: not needed at today's traffic; see Consequences for when to revisit.
- Cloudflare's proxy to cache the prerendered public pages and for its request stats (2026-12-12): the records for `checkmeup.net` stay "DNS only". The proxy covers the whole host, not chosen paths, so besides the per-IP rate limits it would make `mise run traffic` count Cloudflare's edge servers instead of visitors, put Let's Encrypt renewal by kamal-proxy behind Cloudflare's TLS, risk bot protection blocking the `curl` pings of cron monitors into false alerts, and take the site down with Cloudflare's own outages. The gain is small: the pages are already static and fast, Cloudflare doesn't cache HTML without a Cache Rule and a purge on each deploy, and it serves no cached page while the server is down.
- Deploying by hand with `kamal deploy` (until 2026-07-18): replaced by deploying from CI on every merge.
- The landing pages as a site of their own, apart from the app (2026-12-12): prerendering (PRD prerendering) already gives search engines real pages, which is what a split usually buys. It would cost two deploys and versions, the app on a subdomain with the `access_token` cookie across hosts (ADR auth) and redirects for indexed URLs, traffic and SEO scripts rewritten for two hosts, and shared tokens, components and checkers. Revisit when someone other than a developer runs the landing through a CMS.

## Consequences

- One server is a single point of failure.
- Nothing in front of the server absorbs a volumetric attack. Revisit the CDN/WAF when the first attack takes the site down or paying users depend on its uptime.
- One version covers the whole monorepo; deploying `apps/api` and `apps/web` separately would mean revisiting this.
