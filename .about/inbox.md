# Inbox

## Free tools without sign-up

2026-10-17 · traffic review · kept 2026-11-22

Public, no-account checkers people search for: SSL certificate, domain expiry (RDAP/WHOIS), DNS lookup, TCP port, cron expression explainer. The backend already has `rdap`, `whois` and the worker's checks; each result offers to monitor it automatically. Also linkable assets for directories and Show HN (see "Launch and directory listings"). Needs per-IP rate limits and SSRF-safe targets. SSL and domain expiry checkers came first (PRD free-tools), the DNS lookup followed on 2026-10-31 (`/tools/dns-lookup`), and the cron explainer on 2026-11-21 (`/tools/cron-expression`), the one that leads to cron monitoring, the product's core. Only the TCP port checker remains, a non-goal of PRD free-tools for now, waiting on the tools' 2026-12-15 success signal. Settled when it is built or dropped.

## Stack-specific cron guides

2026-10-17 · traffic review · kept 2026-11-22

Long-tail guides: monitoring a Kubernetes CronJob, a GitHub Actions schedule, Laravel's scheduler, systemd timers, Celery beat. Pairs with the CLI wrapper in `docs/proposals/bucket-list.md`. The GitHub Actions one shipped on 2026-11-13 (`/blog/github-actions-cron-monitoring-guide`), picked because the head term "cron job monitoring" sits at position 73.6 while the tail is open, and because GitHub disabling a schedule after 60 days without commits is a failure the product's own dead man's switch catches. The other four wait on what that one does: whether it takes impressions, and on which queries. Settled when the stacks to cover are picked and written, or the idea is dropped.

## Launch and directory listings

2026-10-17 · traffic review · kept 2026-12-12

Channels only the founder can post to, for the outside signals a young domain needs to rank: almost no clicks come from search yet (Search Console and `mise run traffic` hold the numbers). Done: awesome-monitoring listed ([PR #121](https://github.com/Enapiuz/awesome-monitoring/pull/121), merged 2026-10-30); AlternativeTo and SaaSHub pages filled in, SaaSHub's "Product of the Day" judged not worth the weeks of voting; awesome-status-pages is closed to Checkmeup (CLAUDE.md). Left to do:

- awesome-devops: reopen [PR #636](https://github.com/wmariuss/awesome-devops/pull/636) after 2026-12-12 21:13 UTC, when `checkmeup/checkmeup` (created 2026-06-12T21:13:29Z) turns 6 months old; the PR was still closed on 2026-12-12 (`gh pr reopen 636 -R wmariuss/awesome-devops`, then an empty push to rerun the check).
- Show HN: [item 50235049](https://news.ycombinator.com/item?id=50235049) stays `dead` after asking `hn@ycombinator.com` to unflag it; repost after a few weeks of commenting from the founder's account, on a Tuesday–Thursday around 8–10am US Eastern, without changing the text. HN and Reddit gate posting on karma, and generated comments are against HN's rules, so Claude doesn't comment.
- Cross-posts with a canonical link to the blog, one every few days, each marked AI-assisted as [DEV's guidelines](https://dev.to/guidelines-for-ai-assisted-articles-on-dev) require (DEV's AI Disclosure set to "Some AI" and a closing line, added to the earlier ones on 2026-11-19): dev.to has RDAP vs WHOIS, the SSL story, the cron guide and, since 2026-11-19, the domain expiry post, the first with a cover image; "Three Days to MVP" is next; [checkmeup.hashnode.dev](https://checkmeup.hashnode.dev) has the same four, with the same closing line, covers on the cron guide and the domain expiry post, and the publication's description, logos and social image filled in (2026-11-19); Hashnode drops a cover set on a draft when it is published, so a cover goes on after publishing, through Update. Since 2026-11-22 every page has its own social image (`https://checkmeup.net/img/og/<page path>.png`, PRD social-images), which can serve as a post's cover on both. No visit has come from either yet. HackerNoon is dropped: it rejected the GitHub Actions guide on 2026-11-18 because a canonical link to checkmeup.net makes a post brand content, published only for a paid brand credit.
- Product Hunt, Reddit (r/webdev, r/selfhosted, r/freelance), Indie Hackers: not tried.

Settled when the channels are chosen and tried.

## Idea: an email authentication monitor

2026-11-22 · chainofsale session · kept 2026-11-23

The DNS monitor compares a record's text, not whether it is right (the DNS record monitoring guide says so), so a broken SPF string or a DMARC record left at `p=none` reads as fine. A monitor for a domain could check the records themselves: DMARC present and its policy, SPF valid and within its 10 DNS lookups, a DKIM selector the user names published. It is cheap on top of the DNS worker, and a DNS monitor already accepts `_dmarc.<domain>` today. MXToolbox, dmarcian, EasyDMARC and Postmark offer the checks; their core is reading DMARC aggregate reports, which would be a product of its own and stays out. Settled by deciding whether it is worth a PRD, from whether "SPF checker" or "DMARC checker" searches would bring traffic as a free tool first. Kept on 2026-11-23 to wait for the free tools' 2026-12-15 success signal (Inbox "Free tools without sign-up"): if the existing checkers bring traffic, an SPF/DMARC checker is the next free tool to try, and the monitor would follow it.

## Free checker visitors don't sign up

2026-11-30 · SEO and traffic review · kept 2026-12-05

Search now brings people to the free tools: Search Console's last 28 days have 22 clicks against 1 before, 19 of them to `/tools/domain-expiry-checker` (top query "domain redemption period check"), and `mise run traffic` shows about 23 visitors a day who load the JS, twice the week before. But no one signed up from 2026-07-11 to 2026-12-01, though 36 such visitors opened `/sign-up` in four weeks; sign-up itself was checked working around 2026-11-23. The three who signed up from 2026-12-01 to 2026-12-04 didn't come through a checker: one from `/pricing`, one from ChatGPT landing on `/dns-monitoring`, one from an unknown source. The "Monitor it free" link under a checker's result (`apps/web/src/components/ToolChecker.vue`) goes to a bare `/sign-up` and drops the domain just checked. The cheapest fix, built on 2026-11-30 (PRD free-tools): the SSL and domain checkers pass the host or domain on to sign-up, which creates its monitor right after the account; the DNS and cron checkers lead to the dashboard's prefilled form (PRD onboarding). Settled after the free tools' 2026-12-15 success signal (Inbox "Free tools without sign-up"), by whether checker visitors now sign up or the tools are judged not to lead to sign-ups. On 2026-12-05 search still led almost only to a checker: Search Console's last 28 days had 32 clicks (2 the 28 days before), 30 of them to `/tools/domain-expiry-checker`. On 2026-12-07 it had 40 clicks, 37 of them to that checker, but most look like a bot's: 33 came from three queries, "domain redemption period check" (14 clicks of 18 impressions, average position 38.6), "check if domain is expired" (12 of 25, 49.2) and "find when a domain expires" (7 of 7, 48), a click rate people don't reach on the fourth or fifth page of results, and since 2026-11-26 all three were clicked on the same days (2026-11-26, 11-28, 12-01, 12-04) with none between. That leaves about 7 clicks in 28 days, so on 2026-12-15 judge the checkers by the runs and "Monitor it free" clicks in `mise run traffic` (counted since 2026-12-06, none by 2026-12-07), not by Search Console's clicks. The same day had 4 sign-ups in the last 7 days, 2 of them with a monitor, and 116 visitors who load the JS from 2026-11-30 to 2026-12-06, against 156 the week before. On 2026-12-09 Search Console's last 28 days had 52 clicks (2 the 28 days before), 49 of them to that checker; the three bot-like queries had 42 of them, and a fourth of the same kind appeared, "find out when a domain expires" (4 clicks of 4 impressions), which still leaves about 6 clicks from people. The checkers had 1 run and no "Monitor it free" click from 2026-12-06 to 2026-12-09, and 107 visitors loaded the JS from 2026-12-02 to 2026-12-08, against 162 the week before. Of the 4 sign-ups in the last 7 days none came through a checker: the two on 2026-12-09 landed on `/` with no referrer, and one of them set up an uptime monitor and a status page for it.

## Drop the alert limit and filter from SSL and domain monitors

2026-12-11 · PR 288 (PRD expiry-thresholds)

PR 288 took the alert limit and alert filter out of the SSL and domain forms, and expiry warnings no longer heed them; only error alerts still read `max_alerts_per_incident` and `alert_after_n_failures`, and the API still accepts both. Next release, once no SSL or domain monitor in production has a value other than the defaults (3 and 0; none had on 2026-12-11), drop them from those monitors: the request and response fields, the queries' use of them, then the columns in a later migration (ADR infrastructure: the code stops reading them a release before the migration drops them). Error alerts then keep their fixed behavior: after a failed recheck, once a day, at most three. Settled when the columns are gone.

## Paddle webhooks don't check the subscription they're about

2026-12-12 · PR 264 (PRD billing)

A `subscription.*` webhook moves the org named in its `custom_data.org_id` to the event's plan and stores the event's subscription ID, whatever subscription the org already has (`decodeWebhookTarget` and `applyPaddlePlanUpdate` in `apps/api/internal/handler/billing.go`). So a second subscription on the org, an old or a stray one, renews or cancels and flips the org's plan: the way an org upgraded by a second checkout fell back to Solo. PR 264 stops new second subscriptions. Settled when a webhook for a subscription other than the org's own is ignored, or a decision says why it's applied, with a test either way.

## A shutdown test can hang until the package times out

2026-12-12 · Go test run for PR 264

`TestRun_FinishesARequestInFlightBeforeReturning` (`apps/api/internal/server/server_test.go`) picks a free port, closes it, then starts the server on it. If something takes the port in between, `Run` fails to listen and the test waits on `<-started` forever: the `internal/server` package hit the 10-minute timeout once, then passed on a rerun. Settled when the test fails fast instead, e.g. by selecting on `runErr` beside `started` or by handing `Run` the listener it picked.

## Give an org a paid plan for free

2026-12-12 · question in a Claude session · kept 2026-12-12

The founder wants to give a paid plan away: as a gift, to friends, or to their own org. Nothing does it today: only a Paddle webhook sets `orgs.plan` (`UpdateOrgPlan` in `apps/api/internal/handler/billing.go`). Setting the plan with a hand-written `UPDATE orgs SET plan = …` in production works, since limits read only `orgs.plan` and an org with no Paddle subscription gets no webhook to reset it, but such an org can't drop to Hobby itself (`ChangePlan` answers `no_subscription`), lowering it by hand doesn't re-apply the limits (only the webhook path pauses monitors and disables channels over them), and nothing ends it. The other way is through Paddle: a 100% discount code on a normal checkout, so plan changes, cancellation and limits all keep working through webhooks. Settled by choosing one of them, a Paddle discount, a documented SQL runbook, or a command or admin endpoint with a PRD, or by deciding against it.
