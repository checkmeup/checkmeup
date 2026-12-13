# Inbox

## Custom domains for status pages

2026-12-13 · homepage review · in progress

The pricing table promises "White-label status pages" from Solo up, but a page lives at `checkmeup.net/status/<slug>`: an agency that buys a plan for white-label gets our URL. An independent review of the homepage on 2026-12-13 flagged it as a promise the product doesn't keep. ADR status-pages now allows a page on a custom domain (`status.client.com`), and ADR product lets copy say white-label for it. Taken into work on 2026-12-13. Settled when custom domains ship, or, if they slip, by renaming the pricing row to "Status pages without our branding".

## Free tools without sign-up

2026-10-17 · traffic review · kept 2026-12-12

Public, no-account checkers people search for: SSL certificate, domain expiry (RDAP/WHOIS), DNS lookup, TCP port, cron expression explainer. The backend already has `rdap`, `whois` and the worker's checks; each result offers to monitor it automatically. Also linkable assets for directories and Show HN (see "Launch and directory listings"). Needs per-IP rate limits and SSRF-safe targets. SSL and domain expiry checkers came first (PRD free-tools), the DNS lookup followed on 2026-10-31 (`/tools/dns-lookup`), and the cron explainer on 2026-11-21 (`/tools/cron-expression`), the one that leads to cron monitoring, the product's core. Only the TCP port checker remains, a non-goal of PRD free-tools for now, waiting on the tools' 2026-12-15 success signal. Settled when it is built or dropped. By 2026-12-12 the checkers had 2 runs and no "Monitor it free" click since 2026-12-06 (`mise run traffic`).

## Stack-specific cron guides

2026-10-17 · traffic review · kept 2026-12-12

Long-tail guides: monitoring a Kubernetes CronJob, a GitHub Actions schedule, Laravel's scheduler, systemd timers, Celery beat. Pairs with the CLI wrapper in `docs/proposals/bucket-list.md`. The GitHub Actions one shipped on 2026-11-13 (`/blog/github-actions-cron-monitoring-guide`), picked because the head term "cron job monitoring" sits at position 73.6 while the tail is open, and because GitHub disabling a schedule after 60 days without commits is a failure the product's own dead man's switch catches. The other four wait on what that one does: whether it takes impressions, and on which queries. Settled when the stacks to cover are picked and written, or the idea is dropped. On 2026-12-12 the guide had 222 impressions and 1 click in Search Console's last 28 days; Search Console names the queries behind only 18 of those impressions, all GitHub Actions ones: "github actions cron" (8), "github actions schedule cron documentation" (7) and three with one each; the page's average position is 23.

## Launch and directory listings

2026-10-17 · traffic review · kept 2026-12-12

Channels only the founder can post to, for the outside signals a young domain needs to rank: almost no clicks come from search yet (Search Console and `mise run traffic` hold the numbers). Done: awesome-monitoring listed ([PR #121](https://github.com/Enapiuz/awesome-monitoring/pull/121), merged 2026-10-30); AlternativeTo and SaaSHub pages filled in, SaaSHub's "Product of the Day" judged not worth the weeks of voting; awesome-status-pages is closed to Checkmeup (CLAUDE.md). Left to do:

- awesome-devops: reopen [PR #636](https://github.com/wmariuss/awesome-devops/pull/636) after 2026-12-12 21:13 UTC, when `checkmeup/checkmeup` (created 2026-06-12T21:13:29Z) turns 6 months old; the PR was still closed on 2026-12-12 (`gh pr reopen 636 -R wmariuss/awesome-devops`, then an empty push to rerun the check).
- Show HN: [item 50235049](https://news.ycombinator.com/item?id=50235049) stays `dead` after asking `hn@ycombinator.com` to unflag it; repost after a few weeks of commenting from the founder's account, on a Tuesday–Thursday around 8–10am US Eastern, without changing the text. HN and Reddit gate posting on karma, and generated comments are against HN's rules, so Claude doesn't comment.
- Cross-posts with a canonical link to the blog, one every few days, each marked AI-assisted as [DEV's guidelines](https://dev.to/guidelines-for-ai-assisted-articles-on-dev) require (DEV's AI Disclosure set to "Some AI" and a closing line, added to the earlier ones on 2026-11-19): dev.to has RDAP vs WHOIS, the SSL story, the cron guide and, since 2026-11-19, the domain expiry post, the first with a cover image; "Three Days to MVP" is next; [checkmeup.hashnode.dev](https://checkmeup.hashnode.dev) has the same four, with the same closing line, covers on the cron guide and the domain expiry post, and the publication's description, logos and social image filled in (2026-11-19); Hashnode drops a cover set on a draft when it is published, so a cover goes on after publishing, through Update. Since 2026-11-22 every page has its own social image (`https://checkmeup.net/img/og/<page path>.png`, PRD social-images), which can serve as a post's cover on both. No visit has come from either yet. HackerNoon is dropped: it rejected the GitHub Actions guide on 2026-11-18 because a canonical link to checkmeup.net makes a post brand content, published only for a paid brand credit.
- Product Hunt, Reddit (r/webdev, r/selfhosted, r/freelance), Indie Hackers: not tried.
- MCP server directories: the official MCP Registry lists `net.checkmeup/checkmeup` since 2026-12-12 (`server.json`, domain proof at `/.well-known/mcp-registry-auth`), which PulseMCP and others read. Left: a PR to jaw9c/awesome-remote-mcp-servers, whose CONTRIBUTING asks for OAuth while its README and table accept API keys; mcp.so, whose remote-server form showed only a paid $69 listing; Glama and Smithery, whose rules for a remote URL with a header key couldn't be read. punkpeye/awesome-mcp-servers takes no remote-only servers, and claude.ai's connector directory needs OAuth. mcptry.com lists the server from the registry (68/100, #977 of 2677 in Cloud & DevOps on 2026-12-12); `icons` and `websiteUrl` in `server.json` (PR 304) add 7 once `mcp-publisher publish` sends version 1.83.0 to the registry. A TXT record `mcptry-verify=…` on `checkmeup.net`, added in Cloudflare on 2026-12-12, claims the listing for 5 more and a "Maintained by" line; its README badge is left out, an ad for mcptry and an outside image in the README. The landing page for them is the article `/blog/mcp-server-monitoring-guide`, also on dev.to and Hashnode since 2026-12-12.

Settled when the channels are chosen and tried.

## Idea: an email authentication monitor

2026-11-22 · chainofsale session · kept 2026-12-12

The DNS monitor compares a record's text, not whether it is right (the DNS record monitoring guide says so), so a broken SPF string or a DMARC record left at `p=none` reads as fine. A monitor for a domain could check the records themselves: DMARC present and its policy, SPF valid and within its 10 DNS lookups, a DKIM selector the user names published. It is cheap on top of the DNS worker, and a DNS monitor already accepts `_dmarc.<domain>` today. MXToolbox, dmarcian, EasyDMARC and Postmark offer the checks; their core is reading DMARC aggregate reports, which would be a product of its own and stays out. Settled by deciding whether it is worth a PRD, from whether "SPF checker" or "DMARC checker" searches would bring traffic as a free tool first. Kept on 2026-11-23 to wait for the free tools' 2026-12-15 success signal (Inbox "Free tools without sign-up"): if the existing checkers bring traffic, an SPF/DMARC checker is the next free tool to try, and the monitor would follow it.

## Free checker visitors don't sign up

2026-11-30 · SEO and traffic review · kept 2026-12-12

Search now brings people to the free tools: Search Console's last 28 days have 22 clicks against 1 before, 19 of them to `/tools/domain-expiry-checker` (top query "domain redemption period check"), and `mise run traffic` shows about 23 visitors a day who load the JS, twice the week before. But no one signed up from 2026-07-11 to 2026-12-01, though 36 such visitors opened `/sign-up` in four weeks; sign-up itself was checked working around 2026-11-23. The three who signed up from 2026-12-01 to 2026-12-04 didn't come through a checker: one from `/pricing`, one from ChatGPT landing on `/dns-monitoring`, one from an unknown source. The "Monitor it free" link under a checker's result (`apps/web/src/components/ToolChecker.vue`) goes to a bare `/sign-up` and drops the domain just checked. The cheapest fix, built on 2026-11-30 (PRD free-tools): the SSL and domain checkers pass the host or domain on to sign-up, which creates its monitor right after the account; the DNS and cron checkers lead to the dashboard's prefilled form (PRD onboarding). Settled after the free tools' 2026-12-15 success signal (Inbox "Free tools without sign-up"), by whether checker visitors now sign up or the tools are judged not to lead to sign-ups. On 2026-12-05 search still led almost only to a checker: Search Console's last 28 days had 32 clicks (2 the 28 days before), 30 of them to `/tools/domain-expiry-checker`. On 2026-12-07 it had 40 clicks, 37 of them to that checker, but most look like a bot's: 33 came from three queries, "domain redemption period check" (14 clicks of 18 impressions, average position 38.6), "check if domain is expired" (12 of 25, 49.2) and "find when a domain expires" (7 of 7, 48), a click rate people don't reach on the fourth or fifth page of results, and since 2026-11-26 all three were clicked on the same days (2026-11-26, 11-28, 12-01, 12-04) with none between. That leaves about 7 clicks in 28 days, so on 2026-12-15 judge the checkers by the runs and "Monitor it free" clicks in `mise run traffic` (counted since 2026-12-06, none by 2026-12-07), not by Search Console's clicks. The same day had 4 sign-ups in the last 7 days, 2 of them with a monitor, and 116 visitors who load the JS from 2026-11-30 to 2026-12-06, against 156 the week before. On 2026-12-09 Search Console's last 28 days had 52 clicks (2 the 28 days before), 49 of them to that checker; the three bot-like queries had 42 of them, and a fourth of the same kind appeared, "find out when a domain expires" (4 clicks of 4 impressions), which still leaves about 6 clicks from people. The checkers had 1 run and no "Monitor it free" click from 2026-12-06 to 2026-12-09, and 107 visitors loaded the JS from 2026-12-02 to 2026-12-08, against 162 the week before. Of the 4 sign-ups in the last 7 days none came through a checker: the two on 2026-12-09 landed on `/` with no referrer, and one of them set up an uptime monitor and a status page for it. On 2026-12-12 Search Console's last 28 days had 63 clicks (2 the 28 days before) and 4.08K impressions (1.38K), 58 of the clicks to that checker; the four bot-like queries had 55 of them, which leaves about 8 from people. The checkers had 2 runs and no "Monitor it free" click from 2026-12-06 to 2026-12-12, and 101 visitors loaded the JS from 2026-12-05 to 2026-12-11, against 139 the week before. Of the 5 sign-ups in the last 7 days (11 ever) none came through a checker: all five landed on `/` with no referrer, and three of them made a status page.

## Drop the alert limit and filter columns from SSL and domain monitors

2026-12-11 · PR 288 (PRD expiry-thresholds) · kept 2026-12-12

Since 2026-12-12 the API and the worker no longer read or accept `alert_after_n_failures` and `max_alerts_per_incident` on SSL and domain monitors: SSL error alerts use a fixed cap of three (`sslErrorAlertCap` in `apps/api/internal/worker/worker_ssl.go`). The columns stay on `ssl_monitors` and `domain_monitors` with their defaults, because the release before must keep working on the schema (ADR infrastructure). Settled when a migration in a later release drops them; the sqlc models then lose the fields, and the tests that still set them on a `db.SslMonitor` or `db.DomainMonitor` (the "PRD expiry-thresholds: a warning goes out past the alert limit and the alert filter" cases) drop those lines. Dropping them takes two releases, not one: the release running on 2026-12-12 still reads both tables with `SELECT *` and `RETURNING *` (`apps/api/queries/ssl.sql`, `domain.sql`, and `GetSSLMonitorPublic` and `GetDomainMonitorPublic` in `status_pages.sql`), so its sqlc scans expect the columns and a drop would break it during a deploy or a rollback (ADR infrastructure). First a release lists the columns explicitly without these two, then a later one drops them.

## Give an org a paid plan for free

2026-12-12 · question in a Claude session · kept 2026-12-12

The founder wants to give a paid plan away: as a gift, to friends, or to their own org. Nothing does it today: only a Paddle webhook sets `orgs.plan` (`UpdateOrgPlan` in `apps/api/internal/handler/billing.go`). Setting the plan with a hand-written `UPDATE orgs SET plan = …` in production works, since limits read only `orgs.plan` and an org with no Paddle subscription gets no webhook to reset it, but such an org can't drop to Hobby itself (`ChangePlan` answers `no_subscription`), lowering it by hand doesn't re-apply the limits (only the webhook path pauses monitors and disables channels over them), and nothing ends it. The other way is through Paddle: a 100% discount code on a normal checkout, so plan changes, cancellation and limits all keep working through webhooks. Settled by choosing one of them, a Paddle discount, a documented SQL runbook, or a command or admin endpoint with a PRD, or by deciding against it.

## Idea: llms.txt and markdown versions of the public pages

2026-12-12 · review of sistava.com

Built on 2026-12-12 as `/llms.txt` alone, written by the prerender step from the sitemap's pages (ADR seo). Some sites serve their marketing content as plain Markdown for AI crawlers: an `/llms.txt` index, an `/llms-full.txt`, and a `.md` version of each page, betting that products get found through ChatGPT, Claude and Perplexity rather than Google. No AI search engine has said it reads `llms.txt`, and Checkmeup's public pages are already prerendered HTML (PRD prerendering), so the gain is unproven; but it is an evening's work, and one sign-up already came from ChatGPT (2026-12-04, landing on `/dns-monitoring?utm_source=chatgpt.com`). Settled around 2027-01-15, a month after it ships, by whether visitors referred by chatgpt.com, perplexity.ai or claude.ai grew in `mise run traffic`: if not, drop the file; if so, consider `.md` copies of the pages.

## A failure ping for cron monitors

2026-12-12 · a reader comment on the dev.to cron guide

A cron monitor takes only `/ping/<token>` and `/ping/<token>/start` (`apps/api/internal/server/server.go:158`), so a job that knows it failed has no way to say so: the alert waits for the grace period to run out, and the usual `job && curl …` pings anyway when a script exits 0 after failing. Healthchecks.io takes `/fail` and `/<exit-code>`, so `job; curl …/ping/<token>/$?` reports every run and alerts on a failure at once. Ping recording and incidents already exist. Settled by deciding whether it goes into PRD cron-monitoring, with the path form (`/fail`, an exit code, or both) and whether a non-zero code opens an incident straight away.

## Proof on the homepage

2026-12-13 · homepage review

The homepage shows no sign that anyone else uses Checkmeup: no quotes, no counts, no "used by". Its only proof is the founder's own status strip, whose 4 ms response times come from the server checking itself, which an expert reader notices. An independent review of the page on 2026-12-13 ranked it the biggest gap for a cold visitor. A strip under the hero or above pricing could show what is true today: sites and cron jobs watched and checks run this week, from the database (the stats `apps/web/src/lib/platformStats.ts` holds back until they pass their thresholds), or one or two quotes from early users with a first name and their kind of work. Settled when the homepage shows one, or when it is decided to wait for enough users to quote.

## Even out the monitor type cards

2026-12-13 · homepage review

The six monitor cards on the homepage (`apps/web/src/components/MonitorBento.vue`) don't match: Uptime and Port have no link at their foot, since they have no free checker, and end on empty space beside their row-mates; Port's preview is a dark terminal panel where the other five are light; Cron's corner chip, "Schedule + grace", is sans-serif text where the others are monospace values ("1 min", "daily"). The review of 2026-12-13 suggests the same three slots on every card, a link to the type's page or docs where there is no checker, and one chip style. Settled when the cards match, or when the differences are kept on purpose.

## Sign-in drops the plan picked on a public page

2026-12-13 · homepage review

A paid plan's button on a public page goes to `/sign-up?plan=<plan>`, and sign-up then opens that plan's checkout (`apps/web/src/lib/planChoice.ts`, BillingView's `?upgrade=`). The "Sign in" link on the sign-up page carries a monitor hand-off but not the plan, so someone who already has an account and signs in from there lands on the dashboard, the plan forgotten. Sign-in could take `?plan=` too and go on to `/billing?upgrade=<plan>`. Settled when sign-in carries the plan, or when sign-ins from a plan button turn out too rare to matter.
