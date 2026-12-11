---
title: DoS / Overload Vulnerability Audit
type: reference
status: active
updated: 2026-10-17
tags: [security, dos, audit]
---

# DoS / Overload Vulnerabilities

Security audit findings — unbounded operations a user or attacker could abuse to overload the system.

No open findings as of 2026-07-12 — the manual-incident growth gap noted earlier the same day was resolved by time-based retention rather than a plan-count limit (see below).

The concrete, file/line-cited claims below are now re-checked mechanically by the `overload-audit` skill (`.claude/skills/overload-audit/`) instead of relying on the next person to notice drift by hand — run it periodically or after touching any of the cited files.

---

## Things that are fine

- All six check loops (cron overdue, uptime, SSL, domain, port, dns) bounded via a 50-goroutine semaphore (`checkConcurrency` in `worker.go`) ✓ — fixed 2026-07-04, cron's `checkOverdue` was the last one still processing sequentially; dns added 2026-07-29 (PRD dns-monitoring) following the same pattern; `checkStuckCronRuns` (PRD zombie-job-detection, 2026-07-30) added as a seventh loop, same bounded pattern
- An uptime check reads the response body only for a keyword or JSON assertion, and then only its first 512 KB (`maxKeywordCheckBytes` in `worker_uptime.go`); otherwise it closes the body unread ✓ — fixed 2026-11-24, it used to drain the whole body until the timeout, so a monitor on a large file downloaded it on every check
- `cron_runs` (ADR workers, PRD zombie-job-detection's start-ping/stuck-run table) pruned after 30 days by `DeleteOldCronRuns`, alongside the existing `cron_pings` cleanup (`worker.go`'s `pruneOldPings`) ✓ — added 2026-07-30
- Incident list queries capped at `LIMIT 200` (`queries/monitors.sql`, `queries/uptime.sql`, `queries/port.sql`, `queries/dns.sql`) ✓
- Manual (status-page) incident list queries also capped at `LIMIT 200` (`queries/incidents.sql`'s `ListStatusPageIncidents` and `ListActiveStatusPageIncidentsForPage`) ✓ — fixed 2026-07-12; the public status page's resolved-incidents section was already paginated (`LIMIT $2 OFFSET $3`), but the private dashboard list and the public page's active-incidents section had no cap until this pass
- `uptime_checks`, `port_checks`, and `dns_checks` pruned after 90 days by `DeleteOldUptimeChecks`/`DeleteOldPortChecks`/`DeleteOldDNSChecks`, alongside the existing `cron_pings` cleanup (`worker.go`'s `pruneOldPings`) ✓ — dns added 2026-07-29 (PRD dns-monitoring)
- `ssl_status_changes` and `domain_status_changes` pruned after 90 days by `DeleteOldSSLStatusChanges`/`DeleteOldDomainStatusChanges`, keeping each monitor's last change before then ✓ — added 2026-12-11 (PRD expiry-history)
- `GET /monitors/check-history` (`queries/check_history.sql`, the dashboard's check strips) reads only the last 48 hours and returns one row per monitor and hour, so its output is bounded by the org's plan-limited monitor count × 48, not by how many checks ran; it sits under the authenticated group's 300/min per-org limit ✓ — added 2026-10-15 (redesign v3)
- `sms_messages` (an alert SMS waiting for Twilio's final status callback, ADR alerting) pruned after 7 days by `DeleteOldSMSMessages`, same daily pass; a final callback deletes its row anyway, or keeps it for the worker's next tick to undo its alert's delivery, which then deletes it ✓ — added 2026-10-14
- Resolved manual incidents pruned after 90 days by `DeleteOldStatusPageIncidents`, same daily cleanup pass as the checks above — uniform across every plan, no per-plan creation limit needed ✓ — added 2026-07-12; still-active incidents are exempt regardless of age, only resolved ones age out
- Active (non-resolved) manual incidents capped at 100 per org (`maxActiveIncidents`, `incidents.go`'s `checkActiveIncidentCap`, called from `CreateIncident`) ✓ — added 2026-07-12, closing the remaining gap the 90-day retention above doesn't cover on its own: an org that never resolves anything could otherwise grow `status_page_incidents` unboundedly, since only resolved rows age out. `409 too_many_active_incidents` on the 101st; resolving one frees a slot. Uniform across every plan, same as the retention window.
- Updates on a single incident capped at 100 (`maxUpdatesPerIncident`, `incidents.go`'s `checkUpdateCap`, called from `PostIncidentUpdate`; `ListStatusPageIncidentUpdates` also `LIMIT 200` as defense in depth) ✓ — added 2026-07-12. The more serious of the two remaining incident gaps found in the same pass: `status_public.go`'s `loadActiveIncidents` renders an incident's full update timeline on every unauthenticated visitor's page load, so unlimited updates on one incident would have grown unbounded on the *public* page, not just a private dashboard list. `409 too_many_incident_updates` on the 101st.
- Maintenance windows capped at 100 per org total (`maxMaintenanceWindows`, `maintenance.go`'s `CreateMaintenanceWindow`; `ListMaintenanceWindows` also `LIMIT 200`) ✓ — added 2026-07-12. Unlike incidents, maintenance windows have no retention/pruning of old ones, so this caps cumulative creation rather than a concurrently-active count. `409 too_many_maintenance_windows` on the 101st.
- API keys capped at 100 active per org (`maxAPIKeys`, `api_keys.go`'s `CreateAPIKey`; `ListAPIKeys` also `LIMIT 200`) ✓ — added 2026-07-12. `409 too_many_api_keys` on the 101st; revoking one frees a slot.
- Projects capped at 1000 per org (`maxProjects`, `projects.go`'s `CreateProject`; `ListProjects` also `LIMIT 1000`), the same on every plan (ADR limits, ADR projects) ✓ — added 2026-10-15. `409 too_many_projects` on the 1001st; deleting one frees a slot. Assigning monitors to a project (`PUT /projects/{id}/monitors`) takes at most 1000 per request, the most any plan allows, and runs one batched `UPDATE` per monitor type rather than one per monitor.
- `loadActiveIncidents` (`status_public.go`) fetches every active incident's update timeline in one batched query (`ListStatusPageIncidentUpdatesForIncidents`, `WHERE incident_id = ANY(...)`), not one query per incident ✓ — fixed 2026-07-12. The per-resource caps above bound each piece individually, but a page with many active incidents was still issuing that many separate DB round-trips on every unauthenticated page load before this; now it's always 2 queries regardless of how many active incidents apply to the page.
- Public status page rate-limited at 300/min by IP, same as its badge and `summary.json` endpoints (`server.go`) ✓
- Free SSL and domain expiry checkers (`GET /api/v1/tools/ssl`, `/api/v1/tools/domain`, no auth, PRD free-tools) rate-limited at 5/min by IP each, and the domain one also at 30/min across all visitors, since its WHOIS queries reach the registries that paying domain monitors use (`server.go`) ✓ — added 2026-10-17
- Landing page's platform totals (`GET /api/v1/stats`, no auth) rate-limited at 60/min by IP (`server.go`) and cached in memory for an hour (`stats.go`'s `StatsHandler.load`), so its 30-day counts over the check tables run at most hourly however often the page is loaded ✓ — added 2026-10-15
- Sign-up funnel counts (`POST /api/v1/hit`, no auth, ADR frontend) rate-limited at 60/min by IP (`server.go`); the handler reads nothing and writes nothing, answering 204, since the count is kamal-proxy's log line ✓ — added 2026-12-04
- Every authenticated route carries a blanket 300 req/min-per-org limit on top of any tighter per-route limit (`server.go`) ✓
- Monitor creation is plan-limited (10–1000 per plan) ✓
- Cron pings and uptime check reads are paginated ✓
- Request body capped at 64 KB globally ✓
- Auth and ping endpoints are rate-limited ✓
- All queries use sqlc parameterized statements (no SQL injection) ✓
