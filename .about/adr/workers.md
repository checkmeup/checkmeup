# How monitors are checked: the worker, check mechanics, maintenance and cron runs

Date: 2026-12-28

The worker runs inside the API process with no Redis, job queue or external broker: one shared 30-second tick queries each monitor type for what is due and fans the checks out over a bounded semaphore of goroutines per type (`checkConcurrency = 50`). Under load this delays checks rather than piling up goroutines, and all state stays in PostgreSQL.

An uptime check is one `GET` with the redirects followed; by default it is up only on a final `200` within 10 seconds. Method, timeout and accepted status codes are per-monitor settings (PRD configurable-uptime-checks); these are the defaults, kept strict because most health endpoints answer `200` and anything else is worth an alert. `GET` rather than `HEAD`, because many servers answer `HEAD` differently or not at all.

Every address a user supplies is dialed through `internal/httpsafe`, which refuses loopback, private, link-local (the cloud metadata address included), unspecified and multicast targets on the resolved address, so DNS rebinding doesn't get past it: uptime URLs, port hosts and SSL hostnames here, webhook and Slack URLs in alerting, which also refuse redirects. DNS checks only resolve and never connect, so they need no guard.

A maintenance window hides its monitors from the due/overdue queries, the same way `paused` does, so no check runs, no incident opens, no alert is sent and uptime stats stay clean without a separate exclusion step. Windows are one-off (`starts_at`, optional `ends_at` ended by hand) and cover monitors of any type through a polymorphic join table.

A cron job may send `GET /ping/{token}/start` before it runs, as well as the completion ping `GET /ping/{token}`. Each start closes any run still open, which it supersedes, and opens a row in `cron_runs`; the completion ping closes the latest open run and is a no-op when there is none. A start while another run is open is to be marked as an overlap in the same table (its `overlap` column exists, unused until PRD overlap-detection is built). The start ping never touches `last_ping_at`, `next_ping_at` or `status`. Missed-ping detection works as for a monitor that never sends a start ping, with one exception (2026-12-28, PRD zombie-job-detection): on a monitor with a maximum duration, an open run started after `last_ping_at` keeps the monitor out of the overdue list, since the job is running, not missed. Past the duration the stuck-run check marks the monitor down and opens its incident (`OpenCronStuckIncident`), so one alert goes out, and the completion ping's recovery is the only recovery. The check sits in `ListOverdueCronMonitors`, not in a state change on the start ping, so a lost start ping or a run that never ends changes nothing the worker can't recompute.

## Considered options

- A goroutine and `time.Ticker` per monitor (until 2026-07-10): the original decision, never built that way; the shared tick degrades by delaying checks instead of accumulating long-lived goroutines.
- A job queue (Redis/BullMQ): an extra process to run and pay for, and a producer/consumer layer, for no need at this scale.
- `HEAD`, or `HEAD` with a `GET` fallback, for uptime checks: cheaper, but servers disagree on `HEAD`.
- Teaching the worker an "in maintenance" branch: every check path would need it; the query exclusion needs none.
- A recurring-schedule (RRULE) engine for maintenance windows: deferred; recurrence can later insert concrete windows into the same tables.
- `?state=start` on the existing ping URL: query parameters there are already stored as user metadata.
- A `run_started_at` column on `cron_monitors`: holds only the current run, and two near-simultaneous starts can both miss each other; `cron_runs` turns that race into a false-positive overlap instead of a missed one.

## Consequences

- Only one process's worker ticks: each tick first takes a session-level Postgres advisory lock (`tickLock`), held on a connection of its own until the process stops. A deploy runs the new container beside the old one until the old one stops, and until 2026-12-11 both workers ticked then, so a check could run, and alert, twice. The new worker waits, finishing no tick, so its health check fails if the old one outlives `stallAfter`. More API instances could run behind it, but their workers would only wait.
- A maintenance window that starts mid-incident freezes the incident until the window ends; a cron monitor still overdue at that moment can go down again on the next tick.
