// Counts a step of the sign-up funnel for every visitor, cookie banner or not
// (ADR frontend). The app navigates client-side, so reaching /sign-up by a
// link, or clicking "Monitor it free" under a free checker's result, sends no
// request of its own; this sends one, a bodiless POST the API answers with
// 204. The count is kamal-proxy's log line for it, read by `mise run traffic`
// (scripts/proxy-traffic.py): it carries the step and, for a checker, which
// one, and nothing about the visitor. `hero-sign-up` is the homepage hero's
// URL field sending its URL on to sign-up, `banner-sign-up` the same field in
// the homepage's closing banner, counted apart to see which one people use.
// `dashboard-monitor` is the dashboard's URL field sending a first monitor's
// URL (PRD onboarding), to tell it apart from the monitor type menu.
export type FunnelStep =
  | 'sign-up'
  | 'checker-sign-up'
  | 'hero-sign-up'
  | 'banner-sign-up'
  | 'dashboard-monitor'

export function countFunnelStep(step: FunnelStep, tool?: string) {
  if (typeof navigator === 'undefined' || typeof navigator.sendBeacon !== 'function') return
  const query = new URLSearchParams({ step })
  if (tool) query.set('tool', tool)
  navigator.sendBeacon(`/api/v1/hit?${query}`)
}
