import type { RouteLocationRaw } from 'vue-router'
import { monitorsApi } from '@/api/monitors'
import { type MonitorIntent, intentQuery } from '@/lib/monitorIntent'

// A free checker's hand-off that sign-up turns into the new account's first
// monitor (PRD free-tools): an SSL certificate or a domain, which one value
// fully describes. A DNS host or cron expression needs more than the checker
// saw, so it goes on to the dashboard's prefilled form (PRD onboarding).
export function createsOnSignUp(
  intent: MonitorIntent,
): intent is MonitorIntent & { type: 'ssl' | 'domain' } {
  return intent.type === 'ssl' || intent.type === 'domain'
}

// What the sign-up form says it will watch.
export function signUpMonitorLabel(m: MonitorIntent): string {
  return m.type === 'ssl' ? `the SSL certificate of ${m.target}` : `the domain ${m.target}`
}

// Creates the monitor with the org's default channels and returns its page;
// on any failure, the dashboard with the hand-off, whose first step then
// offers the same monitor prefilled, since the account itself is already made.
export async function createSignUpMonitor(
  m: MonitorIntent & { type: 'ssl' | 'domain' },
): Promise<RouteLocationRaw> {
  try {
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
