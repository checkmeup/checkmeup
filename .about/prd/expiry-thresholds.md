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

## Non-goals

- Thresholds of the user's own: a preset is added when one is asked for.
- More or fewer than three warnings: the alert limit per expiry cycle, 3 by default, is sized for
  three.
- Thresholds set from the certificate's own lifetime.
- Changing thresholds through the public API, which is read-only (PRD public-api).

## Anti-goals

- An owner misses every warning before a certificate or domain expires because of the thresholds
  they chose.

## Acceptance criteria

- A monitor with thresholds 14, 7 and 3 sends no warning at 20 days left, one at 14 or fewer, one
  at 7 or fewer and one at 3 or fewer, each once per expiry cycle.
- A check sends at most one warning, for the lowest threshold crossed, and counts every higher one
  as warned: a monitor first checked at 10 days left with 30, 14 and 7 warns once, for 14 days,
  and not for 30 days the next day.
- The expired alert, the alert filter and the alert limit per expiry cycle work as they do today,
  whatever the thresholds.
- A monitor shows "expiring soon" in the app once its first threshold's days or fewer are left,
  and up while more are left; the detail page and the dashboard's upcoming expirations color the
  days left by that status, not by a fixed 30. The free SSL and domain checkers keep 30.
- A new SSL monitor created without thresholds gets 14, 7 and 3; a new domain monitor gets 30, 14
  and 7. Each monitor's thresholds are returned with it.
- A monitor that existed before this ships has 30, 14 and 7.
- Thresholds other than one of the three presets are refused with `400` and a message listing
  them.
- Saving new thresholds updates the monitor's status from its last known expiry at once, and
  clears its warnings for this cycle; its next daily check then warns for the lowest threshold
  already crossed, if any.
- A check that finds more days left than the first threshold, as after a renewal, clears the
  warnings, as it does today.
