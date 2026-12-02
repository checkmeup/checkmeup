# Inbox

## Free tools without sign-up

2026-10-17 · traffic review · kept 2026-11-22

Public, no-account checkers people search for: SSL certificate, domain expiry (RDAP/WHOIS), DNS lookup, TCP port, cron expression explainer. The backend already has `rdap`, `whois` and the worker's checks; each result offers to monitor it automatically. Also linkable assets for directories and Show HN (see "Launch and directory listings"). Needs per-IP rate limits and SSRF-safe targets. SSL and domain expiry checkers came first (PRD free-tools), the DNS lookup followed on 2026-10-31 (`/tools/dns-lookup`), and the cron explainer on 2026-11-21 (`/tools/cron-expression`), the one that leads to cron monitoring, the product's core. Only the TCP port checker remains, a non-goal of PRD free-tools for now, waiting on the tools' 2026-12-15 success signal. Settled when it is built or dropped.

## Stack-specific cron guides

2026-10-17 · traffic review · kept 2026-11-22

Long-tail guides: monitoring a Kubernetes CronJob, a GitHub Actions schedule, Laravel's scheduler, systemd timers, Celery beat. Pairs with the CLI wrapper in `docs/proposals/bucket-list.md`. The GitHub Actions one shipped on 2026-11-13 (`/blog/github-actions-cron-monitoring-guide`), picked because the head term "cron job monitoring" sits at position 73.6 while the tail is open, and because GitHub disabling a schedule after 60 days without commits is a failure the product's own dead man's switch catches. The other four wait on what that one does: whether it takes impressions, and on which queries. Settled when the stacks to cover are picked and written, or the idea is dropped.

## Launch and directory listings

2026-10-17 · traffic review · kept 2026-11-22

Channels only the founder can post to, for the outside signals a young domain needs to rank: almost no clicks come from search yet (Search Console and `mise run traffic` hold the numbers). Done: awesome-monitoring listed ([PR #121](https://github.com/Enapiuz/awesome-monitoring/pull/121), merged 2026-10-30); AlternativeTo and SaaSHub pages filled in, SaaSHub's "Product of the Day" judged not worth the weeks of voting; awesome-status-pages is closed to Checkmeup (CLAUDE.md). Left to do:

- awesome-devops: reopen [PR #636](https://github.com/wmariuss/awesome-devops/pull/636) after 2026-12-12, when `checkmeup/checkmeup` turns 6 months old (`gh pr reopen 636 -R wmariuss/awesome-devops`, then an empty push to rerun the check).
- Show HN: [item 50235049](https://news.ycombinator.com/item?id=50235049) stays `dead` after asking `hn@ycombinator.com` to unflag it; repost after a few weeks of commenting from the founder's account, on a Tuesday–Thursday around 8–10am US Eastern, without changing the text. HN and Reddit gate posting on karma, and generated comments are against HN's rules, so Claude doesn't comment.
- Cross-posts with a canonical link to the blog, one every few days, each marked AI-assisted as [DEV's guidelines](https://dev.to/guidelines-for-ai-assisted-articles-on-dev) require (DEV's AI Disclosure set to "Some AI" and a closing line, added to the earlier ones on 2026-11-19): dev.to has RDAP vs WHOIS, the SSL story, the cron guide and, since 2026-11-19, the domain expiry post, the first with a cover image; "Three Days to MVP" is next; [checkmeup.hashnode.dev](https://checkmeup.hashnode.dev) has the same four, with the same closing line, covers on the cron guide and the domain expiry post, and the publication's description, logos and social image filled in (2026-11-19); Hashnode drops a cover set on a draft when it is published, so a cover goes on after publishing, through Update. Since 2026-11-22 every page has its own social image (`https://checkmeup.net/img/og/<page path>.png`, PRD social-images), which can serve as a post's cover on both. No visit has come from either yet. HackerNoon is dropped: it rejected the GitHub Actions guide on 2026-11-18 because a canonical link to checkmeup.net makes a post brand content, published only for a paid brand credit.
- Product Hunt, Reddit (r/webdev, r/selfhosted, r/freelance), Indie Hackers: not tried.

Settled when the channels are chosen and tried.

## Idea: an email authentication monitor

2026-11-22 · chainofsale session · kept 2026-11-23

The DNS monitor compares a record's text, not whether it is right (the DNS record monitoring guide says so), so a broken SPF string or a DMARC record left at `p=none` reads as fine. A monitor for a domain could check the records themselves: DMARC present and its policy, SPF valid and within its 10 DNS lookups, a DKIM selector the user names published. It is cheap on top of the DNS worker, and a DNS monitor already accepts `_dmarc.<domain>` today. MXToolbox, dmarcian, EasyDMARC and Postmark offer the checks; their core is reading DMARC aggregate reports, which would be a product of its own and stays out. Settled by deciding whether it is worth a PRD, from whether "SPF checker" or "DMARC checker" searches would bring traffic as a free tool first. Kept on 2026-11-23 to wait for the free tools' 2026-12-15 success signal (Inbox "Free tools without sign-up"): if the existing checkers bring traffic, an SPF/DMARC checker is the next free tool to try, and the monitor would follow it.

## Free checker visitors don't sign up

2026-11-30 · SEO and traffic review

Search now brings people to the free tools: Search Console's last 28 days have 22 clicks against 1 before, 19 of them to `/tools/domain-expiry-checker` (top query "domain redemption period check"), and `mise run traffic` shows about 23 visitors a day who load the JS, twice the week before. But no one has signed up since 2026-07-11, though 36 such visitors opened `/sign-up` in four weeks; sign-up itself was checked working around 2026-11-23. The "Monitor it free" link under a checker's result (`apps/web/src/components/ToolChecker.vue`) goes to a bare `/sign-up` and drops the domain just checked. The cheapest fix, built on 2026-11-30 (PRD free-tools): the SSL and domain checkers pass the host or domain on to sign-up, which creates its monitor right after the account; the DNS and cron checkers lead to the dashboard's prefilled form (PRD onboarding). Settled after the free tools' 2026-12-15 success signal (Inbox "Free tools without sign-up"), by whether checker visitors now sign up or the tools are judged not to lead to sign-ups.

## The sign-up count misses in-app visits to /sign-up

2026-12-02 · traffic review

`mise run traffic`'s sign-up section counts a visitor as having opened `/sign-up` only from a page load of that path in kamal-proxy's log (`scripts/proxy-traffic.py`). A visitor who reaches the form through a link inside the app, from `/pricing` or a free checker's "Monitor it free", navigates client-side, so no request for `/sign-up` reaches the proxy. On 2026-12-02 the one account made shows as opened 0, sent 1, 201: its visitor loaded `/pricing` and got to the form by a link. So "opened" undercounts the commonest way to the form, and opened against sent can't yet tell people leaving the form from the form failing them. A fix would count it from a request the form page itself makes, or from the Referer of the sign-up POST and the API calls the page sends. Settled when "opened" counts in-app visits to the form, or the column is dropped.
