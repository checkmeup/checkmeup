# Configurable expiry warning thresholds

## Problem

SSL and domain monitors warn at 30, 14 and 7 days before expiry, fixed in code. A certificate that
renews itself (Let's Encrypt, autocert) renews at about 30 days left, so its owner gets a needless
"30 days" warning every cycle; as certificate lifetimes shrink (the CA/Browser Forum caps them at
100 days from March 2027 and 47 from March 2029), a 30-day threshold flags a certificate for most
of its life. A domain renewed by hand once a year still needs the 30 days.

## Users

Owners of SSL and domain monitors: those whose certificates renew themselves want a late warning,
those who renew by hand want an early one.

## Success signal

An auto-renewing certificate goes through a renewal cycle with no warning sent, while one whose
renewal failed is still warned about in time to fix it.

## Scope

- Each SSL and domain monitor has three warning thresholds, in days before expiry, picked in its
  create and edit forms from three presets: 30, 14 and 7; 14, 7 and 3; 7, 3 and 1.
- A monitor is "expiring soon" once its first threshold's days or fewer are left, as at 30 today.
- New SSL monitors default to 14, 7 and 3 days; new domain monitors to 30, 14 and 7. Monitors
  created before this ships keep 30, 14 and 7.
- Warnings go out whatever the alert limit and alert filter, which leave the SSL and domain forms.

## Non-goals

- Thresholds of the user's own: a preset is added when one is asked for.
- More or fewer than three warnings.
- Thresholds set from the certificate's own lifetime.
- Changing thresholds through the public API, which is read-only (PRD public-api).

## Anti-goals

- An owner misses every warning before a certificate or domain expires because of the thresholds
  they chose.

## Acceptance criteria

- A monitor with thresholds 14, 7 and 3 sends no warning at 20 days left, one at 14 or fewer, one
  at 7 or fewer and one at 3 or fewer, each once per expiry cycle.
  → test: apps/api/internal/worker/worker_test.go "TestCrossedExpiryThreshold/before the first threshold: none"
  → test: apps/api/internal/worker/worker_test.go "TestCrossedExpiryThreshold/at the first threshold: warns once for it"
  → test: apps/api/internal/worker/worker_test.go "TestCrossedExpiryThreshold/at the second: warns for it"
  → test: apps/api/internal/worker/worker_test.go "TestCrossedExpiryThreshold/at the third: warns for it"
- A check sends at most one warning, for the lowest threshold crossed, and counts every higher one
  as warned: a monitor first checked at 10 days left with 30, 14 and 7 warns once, for 14 days,
  and not for 30 days the next day.
  → test: apps/api/internal/worker/worker_test.go "TestCrossedExpiryThreshold/first checked at 10 days with 30, 14 and 7: warns for 14 and counts 30 as warned"
  → test: apps/api/internal/worker/worker_test.go "TestCrossedExpiryThreshold/the day after: no stale 30-day warning"
- Each warning goes out once its threshold is crossed, whatever the monitor's alert limit and
  alert filter: they are scheduled reminders, at most three a cycle, and a limit of 1 or 2 used to
  drop the most urgent of them. The expired alert works as it does today.
  → test: apps/api/internal/worker/worker_test.go "TestBuildSSLCheckResult/PRD expiry-thresholds: a warning goes out past the alert limit and the alert filter"
  → test: apps/api/internal/worker/worker_test.go "TestCheckDomainMonitors/PRD expiry-thresholds: a warning goes out past the alert limit and the alert filter"
  → test: apps/api/internal/worker/worker_test.go "TestCrossedExpiryThreshold/expired: warns for the last threshold"
  → test: apps/api/internal/worker/worker_test.go "TestCheckDomainMonitors/expiring sends its alert after all three warnings, past the cap, and only once"
- The SSL and domain monitor forms show two alert settings, Send alerts and Expiry warnings; the
  alert limit and alert filter are gone from them, and from the API. An SSL monitor's error alerts
  go out once the recheck fails too, again at each daily check, at most three times an incident,
  whatever values the monitor had.
  → test: apps/web/src/views/SSLMonitorEditView.test.ts "shows only the alert settings that apply to a daily expiry check"
  → test: apps/web/src/views/DomainMonitorEditView.test.ts "shows only the alert settings that apply to a daily expiry check"
  → test: apps/api/internal/worker/worker_test.go "TestBuildSSLCheckResult/a check error alerts at each daily check up to three times, whatever the monitor's old alert filter and limit, and respects muting"
- A monitor shows "expiring soon" in the app once its first threshold's days or fewer are left,
  and up while more are left; the detail page and the dashboard's upcoming expirations color the
  days left by that status, not by a fixed 30. The free SSL and domain checkers keep 30.
  → test: apps/api/internal/worker/worker_test.go "TestBuildSSLCheckResult/PRD expiry-thresholds: with 14, 7 and 3, up at 20 days left and expiring soon at 14"
  → test: apps/api/internal/worker/worker_test.go "TestCheckDomainMonitors/PRD expiry-thresholds: with 7, 3 and 1, 20 days left is up and sends nothing"
  → test: apps/web/src/lib/expiryThresholds.test.ts "follows the monitor's status, not a fixed number of days"
- A new SSL monitor created without thresholds gets 14, 7 and 3; a new domain monitor gets 30, 14
  and 7. Each monitor's thresholds are returned with it.
  → test: apps/api/internal/handler/expiry_thresholds_test.go "TestExpiryThresholds/ssl: a new monitor gets its type's default"
  → test: apps/api/internal/handler/expiry_thresholds_test.go "TestExpiryThresholds/domain: a new monitor gets its type's default"
  → test: apps/web/src/views/SSLMonitorEditView.test.ts "shows the monitor's expiry warnings and saves the preset picked"
- A monitor that existed before this ships has 30, 14 and 7.
  → test: apps/api/internal/handler/expiry_thresholds_test.go "TestExpiryThresholds/ssl: a monitor from before thresholds were picked warns at 30, 14 and 7"
- Thresholds other than one of the three presets are refused with `400` and a message listing
  them.
  → test: apps/api/internal/handler/expiry_thresholds_test.go "TestExpiryThresholds/ssl: a preset is kept, anything else refused with the presets listed"
- Saving new thresholds updates the monitor's status from its last known expiry at once, and
  clears its warnings for this cycle; its next daily check then warns for the lowest threshold
  already crossed, if any.
  → test: apps/api/internal/handler/expiry_thresholds_test.go "TestExpiryThresholds/ssl: new thresholds clear the cycle's warnings and set the status at once"
  → test: apps/api/internal/handler/expiry_thresholds_test.go "TestExpiryThresholds/domain: new thresholds clear the cycle's warnings and set the status at once"
- A check that finds more days left than the first threshold, as after a renewal, clears the
  warnings, as it does today.
  → test: apps/api/internal/worker/worker_test.go "TestBuildSSLCheckResult/more than 30 days left is up and resets alert state"
