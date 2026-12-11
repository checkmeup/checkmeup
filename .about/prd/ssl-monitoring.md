# SSL monitoring: warn before a certificate expires

## Problem

An expired certificate takes a site down with a browser warning, usually discovered by a visitor or a client.

## Users

Developers and freelancers responsible for their own or their clients' domains.

## Success signal

Every certificate is renewed before it expires, with three warnings in hand, at the days ahead its owner picked (PRD expiry-thresholds).

## Scope

- An SSL monitor for a hostname, checking the certificate's issuer, expiry and validity.
- One alert at each of the monitor's three thresholds before expiry (PRD expiry-thresholds), and once the recheck confirms it when the certificate is expired or invalid or the check fails.
- List, detail, edit, pause and resume, delete.

## Non-goals

- Renewing certificates.
- Checking the whole chain against every client's trust store.

## Acceptance criteria

- A full URL entered as the domain is reduced to its hostname.
  → test: apps/api/internal/handler/ssl_monitors_test.go "TestCreateSSLMonitor/hostname is normalised from a full URL"
- A new monitor starts as "waiting" and the detail page says the first check is pending.
  → test: apps/api/internal/handler/ssl_monitors_test.go "TestCreateSSLMonitor/success defaults to waiting status with alerts enabled"
  → test: apps/web/src/views/SSLMonitorDetailView.test.ts "shows the first-check notice when the monitor has never been checked"
- A check records issuer, expiry and days left; more days left than the first threshold is up.
  → test: apps/api/internal/worker/worker_test.go "TestBuildSSLCheckResult/more than 30 days left is up and resets alert state"
- An unreachable host or an invalid certificate is recorded as an error, with its message shown on the detail page, once a recheck about 30 seconds later fails too (ADR alerting).
  → test: apps/api/internal/worker/worker_test.go "TestCheckSSLMonitors/a first error is rechecked about 30 seconds later before the monitor shows Error"
  → test: apps/api/internal/worker/worker_test.go "TestCheckSSLMonitors/a connection failure is recorded as an error status"
  → test: apps/web/src/views/SSLMonitorDetailView.test.ts "shows the error message block when the monitor has an error"
- Crossing one of the monitor's thresholds sends one alert for it, never twice for the same one (PRD expiry-thresholds).
  → test: apps/api/internal/worker/worker_test.go "TestCrossedExpiryThreshold/at the first threshold: warns once for it"
  → test: apps/api/internal/worker/worker_test.go "TestCrossedExpiryThreshold/every threshold already warned: none"
- An expired or invalid certificate, or a host not answering on port 443, alerts once the recheck fails too, again at each daily check up to three times an incident, and a recovery follows when the check works again (ADR alerting). The handshake rejects an expired certificate, so it alerts as an error.
  → test: apps/api/internal/worker/worker_test.go "TestBuildSSLCheckResult/an error after an expiring certificate starts a new incident and alerts"
  → test: apps/api/internal/worker/worker_test.go "TestBuildSSLCheckResult/a check error alerts at each daily check up to three times, whatever the monitor's old alert filter and limit, and respects muting"
  → test: apps/api/internal/worker/worker_test.go "TestBuildSSLCheckResult/a check error sets status error and increments consecutive failures"
  → test: apps/api/internal/worker/worker_test.go "TestBuildSSLCheckResult/a working check after an alerted error sends a recovery and resets the incident"
  → test: apps/api/internal/worker/worker_test.go "TestBuildSSLCheckResult/a working check after an error nobody was alerted about sends no recovery"
- The list shows status, expiry date, days left and issuer; a negative day count shows "Expired".
  → test: apps/web/src/views/MonitorListView.test.ts "renders an SSL row with status, expiry, and issuer"
  → test: apps/web/src/views/MonitorListView.test.ts "shows \"Expired\" for a negative days-until-expiry even with an expiry date"
- Editing changes the name and hostname.
  → test: apps/api/internal/handler/ssl_monitors_test.go "TestUpdateSSLMonitor/success applies changes and normalises the hostname"
- Pausing stops alerts; resuming restores them.
  → test: apps/api/internal/handler/ssl_monitors_test.go "TestPauseResumeSSLMonitor/pause then resume round-trips status"
- Deleting asks for confirmation, then removes the monitor and its history.
  → test: apps/web/src/views/SSLMonitorDetailView.test.ts "deletes the monitor and navigates back to the list on confirm"
- Each certificate is checked once a day.
  → test: apps/api/internal/worker/worker_test.go "TestCheckSSLMonitors/a checked certificate is not checked again until a day later"
