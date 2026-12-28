# Stuck (zombie) job detection

## Problem

A job stuck in a loop or hung on a lock eventually pings, or never fails cleanly, so missed-ping detection doesn't catch it while it burns resources for hours.

## Users

Cron-monitor users whose jobs can hang.

## Success signal

A run that goes past its maximum duration is reported once, as stuck, while it is still running.

## Scope

- An optional start ping, `GET /ping/{token}/start` (ADR workers).
- An optional maximum run duration per monitor.
- One "stuck run" alert per run, and a recovery when it completes or a new run starts.
- With a maximum duration set, a run that started since the last completion ping holds the missed-ping alert: a long run that finishes late isn't a missed run (added 2026-12-28, after a daily job taking 60 to 71 minutes alerted every night past its 1-hour grace, the longest the form offers). Past the maximum duration the stuck run marks the monitor down and opens its incident, with the stuck-run alert as the only one; the completion ping's recovery is then the only recovery.
- Run durations in the ping log.

## Non-goals

- Killing or restarting the user's job.
- Overlapping runs (PRD overlap-detection).

## Acceptance criteria

- A start ping records a run without changing the monitor's last ping, next expected ping or status.
  → test: apps/api/internal/handler/ping_test.go "TestReceivePingStart/records a run without touching monitor ping state (ADR workers)"
- A completion ping closes the open run; with no open run it is accepted exactly as before.
  → test: apps/api/internal/handler/ping_test.go "TestReceivePing/completion ping closes the open run and stamps run_started_at (PRD zombie-job-detection)"
  → test: apps/api/internal/handler/ping_test.go "TestReceivePing/completion ping with no open run is accepted as-is (PRD zombie-job-detection)"
- A maximum duration can be set on create and edit; without one, runs are never checked for being stuck.
  → test: apps/api/internal/handler/monitors_test.go "TestCreateCronMonitor/success with maxDurationMins set (PRD zombie-job-detection)"
  → test: apps/api/internal/worker/worker_test.go "TestCheckStuckCronRuns/a monitor without max_duration_mins set is never selected"
- A run past its maximum duration sends one alert, never repeated for that run; a run within it is left alone.
  → test: apps/api/internal/worker/worker_test.go "TestCheckStuckCronRuns/alerts once on a run that exceeded max_duration_mins, then marks it alerted"
  → test: apps/api/internal/worker/worker_test.go "TestCheckStuckCronRuns/does not re-alert a run that was already flagged"
  → test: apps/api/internal/worker/worker_test.go "TestCheckStuckCronRuns/a run still within its max_duration_mins budget is left alone"
- A stuck run on an up monitor marks it down and opens an incident, with one alert.
  → test: apps/api/internal/worker/worker_test.go "TestCheckStuckCronRuns/a stuck run marks an up monitor down and opens its incident, with one alert"
- When a stuck run's completion recovers the monitor, that recovery is the only alert; a new start ping replacing a stuck run on a down monitor sends none.
  → test: apps/api/internal/handler/ping_test.go "TestReceivePingStart/completing a stuck run that took the monitor down sends one recovery"
  → test: apps/api/internal/handler/ping_test.go "TestReceivePingStart/a start ping superseding a stuck run on a down monitor sends nothing"
- Otherwise a stuck run's completion, or a new start ping replacing it, sends a recovery alert; a run never flagged sends none.
  → test: apps/api/internal/handler/ping_test.go "TestReceivePing/recovery alert fires on completion when the closed run had already been flagged stuck (PRD zombie-job-detection)"
  → test: apps/api/internal/handler/ping_test.go "TestReceivePingStart/recovery alert fires when a new start ping supersedes an already-alerted open run (PRD zombie-job-detection)"
  → test: apps/api/internal/handler/ping_test.go "TestReceivePingStart/a superseded run is over, so later runs send no further recovery for it (PRD zombie-job-detection)"
  → test: apps/api/internal/handler/ping_test.go "TestReceivePing/no recovery alert when the open run was never flagged stuck"
- An open run started since the last ping holds the missed-ping alert on a monitor with a maximum duration, past that duration too; one started before the last ping, or any run on a monitor without a maximum duration, holds nothing.
  → test: apps/api/internal/worker/worker_test.go "TestCheckOverdue/an open run within max_duration_mins holds the missed-ping alert"
  → test: apps/api/internal/worker/worker_test.go "TestCheckOverdue/an open run past max_duration_mins holds it too, for the stuck-run check"
  → test: apps/api/internal/worker/worker_test.go "TestCheckOverdue/an open run that started before the last ping doesn't hold it"
  → test: apps/api/internal/worker/worker_test.go "TestCheckOverdue/without max_duration_mins an open run doesn't hold it"
- Under maintenance, or with alerts off, a stuck run sends nothing.
  → test: apps/api/internal/worker/worker_test.go "TestCheckStuckCronRuns/a monitor under an active maintenance window is excluded"
  → test: apps/api/internal/worker/worker_test.go "TestCheckStuckCronRuns/alerts_enabled=false still marks the run alerted (so it isn't re-evaluated) but sends no alert"
- The ping log shows each completed run's duration, and "—" for a ping without a start.
  → test: apps/web/src/views/CronMonitorDetailView.test.ts "shows a run duration for a completion ping with a matching start ping (PRD zombie-job-detection)"
  → test: apps/web/src/views/CronMonitorDetailView.test.ts "shows '—' for a ping with no matching start ping"
