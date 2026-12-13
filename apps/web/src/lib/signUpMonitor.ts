import type { RouteLocationRaw } from 'vue-router'
import { monitorsApi } from '@/api/monitors'
import { type MonitorIntent, intentQuery } from '@/lib/monitorIntent'
import { createUptimeMonitorFormState, uptimeMonitorFormPayload } from '@/lib/uptimeMonitorForm'

type CreatedType = 'ssl' | 'domain' | 'uptime'

// A hand-off that sign-up turns into the new account's first monitor: a free
// checker's SSL certificate or domain (PRD free-tools), or the URL typed into
// the homepage hero (PRD onboarding), each fully described by one value. A
// DNS host or cron expression needs more than the checker saw, so it goes on
// to the dashboard's prefilled form.
export function createsOnSignUp(
  intent: MonitorIntent,
): intent is MonitorIntent & { type: CreatedType } {
  return intent.type === 'ssl' || intent.type === 'domain' || intent.type === 'uptime'
}

// A new account is on Hobby, whose fastest uptime check is every 5 minutes.
export const SIGN_UP_UPTIME_INTERVAL_MINS = 5

// What the sign-up form promises to do with the hand-off.
export function signUpMonitorPromise(m: MonitorIntent & { type: CreatedType }): string {
  switch (m.type) {
    case 'ssl':
      return `We'll watch the SSL certificate of ${m.target} and email you before it expires.`
    case 'domain':
      return `We'll watch the domain ${m.target} and email you before it expires.`
    case 'uptime':
      return `We'll check ${m.target} every ${SIGN_UP_UPTIME_INTERVAL_MINS} minutes and email you if it goes down; add Telegram or Slack any time.`
  }
}

// The monitor's name: the URL without its scheme.
function uptimeName(url: string): string {
  return url.replace(/^https?:\/\//, '')
}

// Creates the monitor with the org's default channels and returns its page;
// on any failure, the dashboard with the hand-off, whose first step then
// offers the same monitor prefilled, since the account itself is already made.
export async function createSignUpMonitor(
  m: MonitorIntent & { type: CreatedType },
): Promise<RouteLocationRaw> {
  try {
    if (m.type === 'uptime') {
      const form = {
        ...createUptimeMonitorFormState(),
        name: uptimeName(m.target),
        url: m.target,
        intervalMins: SIGN_UP_UPTIME_INTERVAL_MINS,
      }
      const created = await monitorsApi.createUptime(uptimeMonitorFormPayload(form))
      return { name: 'uptime-monitor-detail', params: { id: created.id } }
    }
    if (m.type === 'ssl') {
      const created = await monitorsApi.createSSL({ name: m.target, hostname: m.target })
      return { name: 'ssl-monitor-detail', params: { id: created.id } }
    }
    const created = await monitorsApi.createDomain({ name: m.target, domain: m.target })
    return { name: 'domain-monitor-detail', params: { id: created.id } }
  } catch {
    return { name: 'dashboard', query: intentQuery(m) }
  }
}
