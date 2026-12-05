---
name: seo-traffic-review
description: Check the live site's SEO, traffic, sign-ups and Search Console, and say what changed since the last review. Use when asked to "check SEO", "check traffic", "Search Console", "Web Analytics", "any changes?", or for the periodic SEO and traffic review.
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
4. **Search Console**, in Claude in Chrome. After each `navigate`, take a screenshot before
   `get_page_text`: right after navigation the page isn't readable yet.
   - Totals and top queries, 28 days against the 28 before:
     `https://search.google.com/search-console/performance/search-analytics?resource_id=sc-domain%3Acheckmeup.net&num_of_days=28&compare_date=PREV`
   - Top pages: the same URL with `&breakdown=page`.
   - Indexing: `https://search.google.com/search-console/index?resource_id=sc-domain%3Acheckmeup.net`.
     The expected non-indexed reasons are `noindex` (release notes), robots.txt (app routes),
     redirects, and 404 on `/webhook/paddle` and `/ping/`; report any other.
5. **GA4:** open `https://analytics.google.com/analytics/web/` only if Claude in Chrome is allowed
   on that site. On "Permission denied for this action on this domain", say so in one line and
   move on; GA4 sees only visitors who accept the cookie banner, and the log above counts everyone.

Report in the order above, leading with what changed. Close the Chrome tab you opened.
