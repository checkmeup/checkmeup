---
name: seo-traffic-review
description: Check the live site's SEO, traffic, sign-ups, Search Console and Bing Webmaster Tools, and say what changed since the last review. Use when asked to "check SEO", "check traffic", "Search Console", "Bing", "Web Analytics", "any changes?", or for the periodic SEO and traffic review.
---

# SEO and traffic review

Run the steps in order; each ends on output to report. Then answer "what changed" against the
numbers the last review wrote down: the `.about/inbox.md` items dated `SEO and traffic review` or
`traffic review`, and their `kept` notes.

1. **Site:** `scripts/seo-check.sh` checks every sitemap URL, redirects, the 404 page, release
   notes' `noindex`, the IndexNow key and the checker API against ADR seo. Report its FAIL lines,
   or that all passed. `gh run list --workflow=release.yml -L 3` shows the last deploys.
2. **Traffic:** `mise run traffic` (ADR frontend says what each column counts). Compare the last
   7 days of `js_visitors` with the 7 before, and read the sign-up, free checker and trail
   sections.
3. **Sign-ups:** `mise run signups`.
4. **Search Console**, in Claude in Chrome. After each `navigate`, wait 3 seconds before
   `get_page_text`: right after navigation the page isn't readable yet, a screenshot included.
   - Totals and top queries, 28 days against the 28 before:
     `https://search.google.com/search-console/performance/search-analytics?resource_id=sc-domain%3Acheckmeup.net&num_of_days=28&compare_date=PREV`
   - Top pages: the same URL with `&breakdown=page`.
   - Indexing: `https://search.google.com/search-console/index?resource_id=sc-domain%3Acheckmeup.net`.
     The expected non-indexed reasons are `noindex` (release notes), robots.txt (app routes),
     redirects, and 404 on `/webhook/paddle` and `/ping/`; report any other.
5. **Bing Webmaster Tools**, in the same tab:
   - Clicks, impressions and keywords, 3 months by default:
     `https://www.bing.com/webmasters/searchperf?siteUrl=https://checkmeup.net/`
   - IndexNow: `https://www.bing.com/webmasters/indexnow?siteUrl=https://checkmeup.net/`. A
     deploy submits only the pages it changed (`scripts/indexnow.mjs`; its log says `0 changed`
     when none), so no submission since the last deploy is not by itself a fault.
6. **GA4:** open Checkmeup's property directly,
   `https://analytics.google.com/analytics/web/#/a399961704p544091556/reports/intelligenthome`:
   the bare GA4 URL opens another property of the same Google account. Report active users,
   sessions and key events (`sign_up`) for 30 days. GA4 sees only visitors who accept the cookie
   banner, so a handful is expected; the log above counts everyone. On "Permission denied for this
   action on this domain", say so in one line and move on.

Report in the order above, leading with what changed. Close the Chrome tab you opened.
