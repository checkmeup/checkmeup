---
title: Feature Bucket List — Competitor Gap Analysis
type: proposal
status: proposed
updated: 2026-12-12
tags: [features, competitors, backlog]
---

# Feature bucket list — competitor gap analysis

Features [healthchecks.io](https://healthchecks.io/), [uptimerobot.com](https://uptimerobot.com/) and [cronitor.io](https://cronitor.io/) have and Checkmeup doesn't, from an audit on 2026-06-23, with [uptime.com](https://uptime.com/) and UptimeRobot looked at again on 2026-12-12. Only gaps are listed: anything shipped or already a PRD is left out.

Not a committed plan. When an item gets prioritized, write its PRD in [`.about/prd/`](../../.about/prd/) and add it to [`roadmap.md`](../roadmap.md).

---

## Monitor types

- **ICMP ping monitoring** — the simplest "is it reachable at all" check, below HTTP and TCP. UptimeRobot.
- **Third-party service monitoring** — watch the status of a service a site depends on (Stripe, AWS, Cloudflare) and alert when it degrades. UptimeRobot (marked New, counted per plan) and uptime.com ("Cloud Status") both added it by 2026-12.
- **UDP monitoring** — UptimeRobot, on paid plans. Rarely what a web developer needs.
- **30-second check interval** — deferred in [ADR billing](../../.about/adr/billing.md): the schema and the worker count in minutes.

## Alerting integrations

- **PagerDuty / Opsgenie** (and Spike.sh, PagerTree) — on-call routing, not just a notification. Healthchecks.io has both. Most useful to Startup and Enterprise teams already running rotations; it would be one more channel type on [PRD notification-channels](../../.about/prd/notification-channels.md).
- **Microsoft Teams / Mattermost** — UptimeRobot puts them with Slack and Telegram on every paid plan; Checkmeup has neither.
- **Repeated alerts while down** — a reminder every N minutes while a monitor stays down, until it recovers or someone acknowledges it. UptimeRobot ("recurring and prolonging notifications", paid plans). Checkmeup resends only an alert nothing delivered ([ADR alerting](../../.about/adr/alerting.md)).
- **Notify-only recipients** — someone who gets the alerts without an account. UptimeRobot sells them as "notify seats". For Checkmeup's customer that is the client, who hears about an outage without a login.
- **Voice call alerts** — a louder escalation than SMS. UptimeRobot and Healthchecks.io. Needs a telephony provider decision, like SMS did.
- **Zapier** — both competitors have it, but the generic webhook ([PRD webhook-alerts](../../.about/prd/webhook-alerts.md)) already covers most of it, since Zapier can be triggered by a webhook. Not worth a dedicated integration unless users ask.

## Status pages

- **Visitor email subscriptions** — a visitor opts in to email when an incident is posted. UptimeRobot. Today an incident is seen only by someone who opens the page.
- **Password-protected status pages** — a client-only page instead of a public one. UptimeRobot. Fits the white-label-for-agencies angle.
- **Noindex toggle** — keep a status page out of search engines. UptimeRobot. Small and cheap.
- **Translations and visitor analytics** — the page in the client's language, and how many people opened it. UptimeRobot, Team plan and up.
- **Custom domains** — UptimeRobot includes one from its $9 Solo plan (2026-12-12), while [ADR status-pages](../../.about/adr/status-pages.md) defers them, from Solo up, until the first paying customer asks, and already picks how to serve them. The largest gap for the freelancer and agency customer ([ADR product](../../.about/adr/product.md)).

## Reports

- **Monthly uptime report by email** — each monitor's uptime, incidents and response time for the month, one email the freelancer can forward to the client as proof of work. UptimeRobot on every paid plan (the first 3 months on Free); uptime.com sells SLA reports.

## Developer experience

- **Cron job output capture (stdout/stderr)** — none of the three competitors does this, so it would be a differentiator. What exists now is narrower: `GET /ping/{token}` stores the query-string params of the latest ping (up to 20 pairs) and the public API returns them as `lastPingMetadata`. Free-text output would need a request body, larger storage and its own retention and size policy.
- **CLI / language SDKs for cron jobs** — Cronitor ships open-source wrappers that run a command and ping on success or failure, instead of a hand-written `curl`. Lowers the setup effort of [PRD cron-monitoring](../../.about/prd/cron-monitoring.md) without changing the ping model.
- **Published check IP ranges** — UptimeRobot publishes the IPs its checks come from so users behind a firewall can allowlist them. A docs page plus a stable egress IP; removes a real blocker for monitoring non-public endpoints.

## Mobile

- **Native app with push notifications** — UptimeRobot has iOS and Android apps. A heavy lift for a one-person team; the responsive web app and existing channels cover "alert me on my phone". Listed as a gap, not a recommendation.

## Trust and access

- **SOC 2 / GDPR / CCPA messaging** — UptimeRobot markets it on Enterprise. A landing-page mention once it is true; no code.
- **Role-based permissions** — UptimeRobot. Depends on [PRD team-management](../../.about/prd/team-management.md) landing first.

---

## Ruled out by existing decisions

- A queue or broker for multi-region scheduling ([ADR workers](../../.about/adr/workers.md)): multi-region checks, if built, have to fit the goroutine worker, e.g. regional workers polling the same database.
- Status-page subdomains ([ADR status-pages](../../.about/adr/status-pages.md)).
- The `Authorization` header for integrations ([ADR auth](../../.about/adr/auth.md)): anything machine-facing authenticates with `X-API-Key`, like the public API.
