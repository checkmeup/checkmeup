# apps/web — the Vue frontend

Vue 3 SPA with public pages prerendered at build time; the Go API serves the built `dist/`. The
root [CLAUDE.md](../../CLAUDE.md) holds the rules on colors, `auth.init()`, lazy chunks and the
TypeScript pin; they apply here too.

## Commands (from `apps/web`)

- One test file: `bunx vitest run src/lib/funnel.test.ts`; all of the web app: `bun run test`.
- Types: `bunx vue-tsc -b`; lint: `bun run lint` (oxlint).
- `mise run dev` from the root runs this app on :5173 with the API on :8080. The landing page's live
  status strip and stats come from production in dev; `LANDING_DATA=local` sends them to the
  local API. Open a status page at `localhost:5173/status/<slug>`, not on :8080.

## Where things go

- API calls: a module in `src/api/` through `client.ts`; its TanStack Query hooks in
  `src/composables/use*.ts`, which keep the query keys in one place (ADR frontend). Keep them
  even when they look like pass-throughs.
- Logic that can be tested without mounting a component: a module in `src/lib/`, which mutation
  testing covers (`mutation-testing` skill).
- Copy for marketing pages: `src/content/`; blog posts: the `release-notes` and
  `monitor-guide-post` skills.
- Analytics: push events to the dataLayer through `src/lib/analytics.ts`, and count funnel steps
  through `src/lib/funnel.ts` (ADR frontend). GA4 tags are set in GTM, not here.
- Tests: `<name>.test.ts` beside the file, Vitest with happy-dom; `src/test/setup.ts` installs
  `@unhead/vue` for every mount.

## A new public page

A route alone isn't enough. Add its path to `staticPaths` in both
`scripts/generate-sitemap.mjs` (sitemap, and through it `llms.txt`) and `scripts/prerender.mts`
(static HTML and social image). No test checks the two lists match. Call `useSeo()` in the view
for its title, description and canonical URL (ADR seo). After the deploy,
`scripts/seo-check.sh` from the root checks every sitemap URL.
