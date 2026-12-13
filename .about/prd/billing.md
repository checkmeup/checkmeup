# Billing: plans, usage and upgrades

## Problem

Checkmeup has to earn money without making a solo developer talk to sales or think about tax, and users need to see what their plan allows before they hit a wall.

## Users

Every org; paying ones on Solo, Startup and Enterprise (ADR billing).

## Success signal

A user upgrades from the billing page in one checkout, and their new limits apply as soon as Paddle confirms it.

## Scope

- A billing page with the plan, price, renewal or end date, and usage against each limit.
- Plan limits enforced by the API with an inline upgrade prompt in the UI.
- Upgrading through Paddle's checkout overlay; managing or cancelling through Paddle's portal.
- Applying plan changes from Paddle's webhook, including downgrades.
- Annual billing (PRD annual-billing).

## Non-goals

- Usage-based or metered pricing (ADR billing).
- Coupons, trials, invoices from Checkmeup.

## Acceptance criteria

- The billing page shows the plan, its price, and usage against the monitor, status page and channel limits; Enterprise, the top plan, shows no upgrade buttons.
  → test: apps/web/src/views/BillingView.test.ts "renders the hobby plan as free with upgrade options for all paid plans"
  → test: apps/web/src/views/BillingView.test.ts "shows the enterprise plan's limits and hides upgrade options for the top plan"
- A usage bar at 90% of its limit or more takes the warning color, not the red that means a monitor is down.
  → test: apps/web/src/views/BillingView.test.ts "fills a usage bar at its plan limit with the warning color, not the down red"
- A paying org sees "Manage subscription"; a Hobby org doesn't.
  → test: apps/web/src/views/BillingView.test.ts "renders monthly pricing and the manage subscription link for a paid plan"
  → test: apps/web/src/views/BillingView.test.ts "does not show the manage subscription link for the hobby plan"
- Creating a monitor or status page past the plan's limit, or an interval below its minimum, gets `402 plan_limit_reached`, and the form shows an upgrade prompt.
  → test: apps/api/internal/handler/monitors_test.go "TestCreateCronMonitor/plan limit enforced at 10 monitors on Hobby"
  → test: apps/api/internal/handler/status_pages_test.go "TestCreateStatusPage/plan limit enforced at 1 status page on Hobby"
  → test: apps/api/internal/handler/uptime_monitors_test.go "TestCreateUptimeMonitor/an interval below the plan minimum is rejected, not silently clamped"
  → test: apps/web/src/views/CronMonitorCreateView.test.ts "shows an upgrade prompt when the plan limit is reached"
- A Hobby org that already has its status page is offered Solo on the new-page form before filling it in, and in place of the 402 prompt; a Hobby org sees the same offer beside the disabled hide-branding option. The offer's button opens Solo's checkout directly (`/billing?upgrade=solo`).
  → test: apps/web/src/views/StatusPageCreateView.test.ts "offers Solo up front when a Hobby org already has its one status page"
  → test: apps/web/src/views/StatusPageCreateView.test.ts "offers Solo instead of a bare error when a Hobby create is refused with a 402"
  → test: apps/web/src/views/StatusPageEditView.test.ts "disables the hide-branding checkbox on Hobby and offers Solo beside it"
  → test: apps/web/src/views/BillingView.test.ts "opens Solo checkout straight away when an in-app offer links with ?upgrade=solo"
- A paid plan chosen on a public pricing table ("Choose Solo") goes to `/sign-up?plan=<plan>`; sign-up says it starts free with no card and that the plan's checkout comes next, and after sign-up opens it (`/billing?upgrade=<plan>`). A visitor who came with a URL to monitor gets that monitor created instead, and the plan is dropped.
  → test: apps/web/src/views/SignUpView.test.ts "names the paid plan picked and opens its checkout after sign-up"
  → test: apps/web/src/views/SignUpView.test.ts "lets a monitor hand-off win over a plan picked on the way"
- On Hobby, choosing a plan opens Paddle's checkout overlay for that plan; with billing not configured, the page says so.
  → test: apps/web/src/views/BillingView.test.ts "starts checkout and opens the Paddle overlay with the returned transaction"
  → test: apps/web/src/views/BillingView.test.ts "shows a not-configured message when billing has not been activated"
- On a paid plan, upgrading changes the existing subscription after a confirm, with a prorated charge, and never starts a second checkout.
  → test: apps/web/src/views/BillingView.test.ts "upgrades a paid plan by changing its subscription after a confirm, without opening checkout"
  → test: apps/api/internal/handler/billing_test.go "TestCreateCheckout/refused while the org has a subscription"
- A signed Paddle webhook for a known price moves the org to that plan; an unsigned or wrongly signed one is refused.
  → test: apps/api/internal/handler/billing_test.go "TestWebhook/known price upgrades the org's plan"
  → test: apps/api/internal/handler/billing_test.go "TestWebhook/invalid signature returns 401"
- A webhook for a subscription other than the org's own, once the org has one, changes nothing: a stray or replaced subscription renewing or cancelling leaves the org's plan as it is.
  → test: apps/api/internal/handler/billing_test.go "TestWebhook/subscription.updated for a subscription other than the org's own is ignored"
  → test: apps/api/internal/handler/billing_test.go "TestWebhook/subscription.canceled for a subscription other than the org's own is ignored"
- A webhook that occurred before the last one applied to the org changes nothing, though Paddle delivers it later (a retry, or out of order): a cancellation stands against an earlier update that arrives after it. One without `occurred_at` is refused.
  → test: apps/api/internal/handler/billing_test.go "TestWebhook/an event that occurred before the last one applied is ignored, though delivered after it"
  → test: apps/api/internal/handler/billing_test.go "TestWebhook/an event with no occurred_at returns 400"
- A cancelled subscription keeps the plan until its period ends ("Access until"), then drops to Hobby.
  → test: apps/api/internal/handler/billing_test.go "TestWebhook/scheduled cancellation marks status cancel_scheduled without downgrading yet"
  → test: apps/api/internal/handler/billing_test.go "TestWebhook/cancellation downgrades to hobby and clears subscription fields"
  → test: apps/web/src/views/BillingView.test.ts "shows \"Access until\" wording when the subscription is cancelled"
- On a downgrade, the newest active monitors and channels beyond the new limit are paused or disabled and the oldest stay on; hidden branding comes back.
  → test: apps/api/internal/handler/billing_test.go "TestWebhook/downgrade to hobby auto-pauses the newest monitors and disables the newest channels beyond the new limit (ADR billing)"
  → test: apps/api/internal/billing/enforce_test.go "TestEnforceMonitorLimit/pauses the newest active monitors beyond limit, leaves the oldest active"
  → test: apps/api/internal/billing/enforce_test.go "TestEnforceHideBrandingLimit/clears hide_branding across every page in the org when not allowed"
- Resuming a paused monitor past the limit is refused with an upgrade prompt.
  → test: apps/api/internal/handler/monitors_test.go "TestPauseResumeCronMonitor/resume is blocked once active monitors are already at the plan limit (ADR billing)"
  → test: apps/web/src/views/CronMonitorDetailView.test.ts "shows an upgrade prompt instead of a plain error when resume is blocked by the plan limit"
