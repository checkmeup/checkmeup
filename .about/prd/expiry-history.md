# Daily history for SSL and domain monitors

## Problem

An SSL or domain monitor keeps only its current status, so a status page paints all 90 days of its
bar, and the dashboard all 48 hours of its strip, with today's status: a certificate that broke
this morning shows 90 red days to a client, and one fixed this morning hides that it was broken.
The page's summary strip works around it by ignoring these monitors on every day but today.

## Users

Visitors of a status page, who read its bar as what happened on each day, and the monitor's owner,
who reads the dashboard strip the same way.

## Success signal

A certificate that fails one day and is fixed the next shows one red day among green ones on the
status page, the dashboard and the summary strip, where today it shows the whole bar in whatever
color it has now.

## Scope

- Each SSL and domain monitor's status is kept for each UTC day, for the last 90 days, and so is
  each day it was paused.
- A status page's 90-day bar and the page's summary strip color each day of these monitors from
  that day's status, and the dashboard's 48-hour strip each hour from that hour's.
- On a status page, a day whose certificate or domain was only expiring soon is green, as today's
  status is (PRD status-pages).
- The daily check runs once each UTC day at the time of day the monitor was created, instead of
  24 hours after the previous check finished, which drifts later each day and now and then skips
  a day.

## Non-goals

- Filling in the days before this ships: there is nothing to fill them from.
- Counting these monitors in the summary strip's uptime percentage: they color its days only.
- A history view or export on the monitor's own page.

## Anti-goals

- A monitor that worked through the 90 days shows gaps or gray days for days it was checked.
- One failing day turns more than that day red, on the bar, the summary strip or the dashboard
  strip.

## Acceptance criteria

- A day on which a check confirmed the certificate or domain as expired or failing is red on the
  status page's bar and the summary strip, even if a later check that day passed, and so are the
  hours it lasted on the dashboard strip; the days and hours before and after keep their own
  colors.
  → test: apps/api/internal/handler/expiry_history_test.go "TestExpiryDayStatuses/a failure only colors the day it happened"
  → test: apps/api/internal/handler/status_public_test.go "TestCheckMonitorBarColorsIncidentDays/ssl: each day takes the status it had that day"
  → test: apps/api/internal/handler/status_public_test.go "TestSummarizeDays_CountsSSLAndDomainMonitorsOnEveryDay"
  → test: apps/api/internal/handler/check_history_test.go "TestExpiryTicks/a failure colors the hour it happened in, and the hours before keep their own"
- Each hour of the dashboard strip takes the worst status the monitor had in that hour, so a
  status that changed during a day, as new expiry thresholds can change it, colors only the hours
  from the change on.
  → test: apps/api/internal/handler/check_history_test.go "TestExpiryTicks/a change colors the hours from its own on, not its whole day"
- A day whose checks all found it valid is green; one whose worst check found it expiring soon is
  green on the status page and summary strip and amber on the dashboard strip.
  → test: apps/api/internal/handler/status_public_test.go "TestCheckMonitorBarColorsIncidentDays/domain: each day takes the status it had that day"
  → test: apps/api/internal/handler/check_history_test.go "TestExpiryTicks/expiring soon is warn"
- A failed check that the recheck about 30 seconds later cleared leaves its day as if it hadn't
  happened, as it opens no alert (ADR alerting).
  → test: apps/api/internal/worker/worker_test.go "TestCheckSSLMonitors/a first error is rechecked about 30 seconds later before the monitor shows Error"
  → test: apps/api/internal/handler/expiry_history_test.go "TestStatusChangesRecordEveryChange"
- A day with no check of its own, such as one the worker was down for or the monitor was under
  maintenance, takes the status of the last check before it, as far back as the kept 90 days go.
  The monitor's current status counts as its last check, so today is colored before today's check
  runs.
  → test: apps/api/internal/handler/expiry_history_test.go "TestExpiryDayStatuses/a status holds from its change until the next, and the days before have no data"
  → test: apps/api/internal/handler/expiry_history_test.go "TestExpiryDayStatuses/a change before the days shown carries into them"
  → test: apps/api/internal/handler/expiry_history_test.go "TestStatusChangesRecordEveryChange"
- A day on which the monitor was paused from start to end has no data; a day paused for part of it
  takes the status of its checks, or of the last check before it when it had none.
  → test: apps/api/internal/handler/expiry_history_test.go "TestExpiryDayStatuses/a day paused from start to end has no data; one paused for part of it keeps its status"
  → test: apps/api/internal/handler/check_history_test.go "TestExpiryTicks/paused since yesterday: the hour it was paused keeps its status"
- A day before the monitor was created has no data, on the bar and the dashboard strip alike; a
  monitor created before this ships has no data for the days before it, rather than days filled
  in from today's status.
  → test: apps/api/internal/handler/check_history_test.go "TestExpiryTicks/created an hour ago: the hours before have no data"
  → test: apps/api/internal/handler/status_public_test.go "TestCheckMonitorBarColorsIncidentDays/ssl: each day takes the status it had that day"
- A day that is 91 or more days old is no longer kept.
  → test: apps/api/internal/worker/expiry_history_test.go "TestPruneOldStatusChanges"
- The summary strip counts these monitors on every day, as the status page's bar shows them, not
  only today (ADR status-pages).
  → test: apps/api/internal/handler/status_public_test.go "TestSummarizeDays_CountsSSLAndDomainMonitorsOnEveryDay"
- After a check, the monitor's next check is due the next UTC day at the time of day it was
  created, whether the check passed, failed after its recheck, or ran late after a deploy.
  → test: apps/api/internal/worker/expiry_history_test.go "TestExpiryDailyCheck_AnchoredToCreationTimeOfDay"
