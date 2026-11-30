# Onboarding: first monitor, then a status page for a client

## Problem

A new account opened on a dashboard that said "Nothing to watch yet." and nothing else, and no email followed sign-up. Three people signed up in all and none of them created a monitor. Search brings visitors to the free checkers, and the checker's "Monitor it free" link dropped the host or expression just checked, so a visitor who signed up started over from a blank form (Inbox "Free checker visitors don't sign up").

## Users

A freelance web developer or small agency who just created an account (ADR product), often straight from a free checker with one site, domain or cron schedule in mind.

## Success signal

Of the sign-ups from 2026-12-01 on, at least half create a first monitor within two days, and at least one creates a status page (baseline: 0 of 3 ever).

## Scope

- The dashboard of an account with no monitor shows two steps instead of an empty state: add a first monitor, then give a client a status page.
- With monitors and no status page, the dashboard keeps the second step as a card the user can hide; hiding it is remembered in that browser.
- A free checker's "Monitor it free" link carries what was checked (`?monitor=ssl|domain|dns|cron&target=…`). Sign-up creates an SSL or domain monitor right after the account (PRD free-tools); a DNS host or cron expression, a monitor sign-up couldn't create, or a hand-off through sign-in goes on to the dashboard, whose first step then offers that monitor with its create form already filled in.
- A welcome email right after sign-up, with the two steps, replies going to the founder.
- One reminder email to a user who still has no monitor 48 hours after sign-up; never a second one, and none for an account older than 7 days when the reminder first runs.

## Non-goals

- Creating a DNS or cron monitor automatically from the checker: one value doesn't describe it fully, so the user sees the form.
- A multi-email drip, newsletters or an unsubscribe list: two emails in all, one of them conditional.
- An uptime or port hand-off: no free checker leads to those monitors.

## Acceptance criteria

- With no monitors, the dashboard shows the two steps and no monitor table.
  → test: apps/web/src/views/DashboardView.test.ts "shows the two onboarding steps when there are no monitors of any type"
- A checker's hand-off is offered as the first step, prefilled; an unknown monitor type is ignored.
  → test: apps/web/src/views/DashboardView.test.ts "offers the monitor a free checker handed off, prefilled"
  → test: apps/web/src/views/DashboardView.test.ts "ignores a hand-off it does not know"
  → test: apps/web/src/lib/monitorIntent.test.ts "reads the type and target a checker hands off"
- The status page step stays until the org has a status page, and can be hidden.
  → test: apps/web/src/views/DashboardView.test.ts "keeps the status page step until the org has a status page"
  → test: apps/web/src/views/DashboardView.test.ts "hides the status page step once dismissed, and remembers it"
- Each checker's sign-up link carries what was checked, and sign-up carries it on to the dashboard.
  → test: apps/web/src/components/ToolChecker.test.ts "shows the expiry, days left and registrar, with an offer to monitor it"
  → test: apps/web/src/views/SignUpView.test.ts "carries a DNS or cron checker's hand-off on to the dashboard"
- The SSL, domain, DNS and cron create forms fill in from `?target=`.
  → test: apps/web/src/views/SSLMonitorCreateView.test.ts "prefills the hostname and name from a free checker's hand-off"
  → test: apps/web/src/views/CronMonitorCreateView.test.ts "prefills the schedule from a free checker's hand-off"
- The welcome and reminder emails go to the user, from noreply, with replies to the founder, and link to the dashboard.
  → test: apps/api/internal/email/email_test.go "TestSender_OnboardingEmails"
- The reminder goes once, only to a user 48 hours to 7 days in whose org has no monitor.
  → test: apps/api/internal/worker/onboarding_test.go "TestRemindOnboarding"
