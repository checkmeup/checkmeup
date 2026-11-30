import type { LocationQuery, RouteLocationRaw } from 'vue-router'
import { monitorsApi } from '@/api/monitors'

// The monitor a free checker hands on to sign-up (PRD free-tools): the host or
// domain just checked, created as the new account's first monitor.
export interface SignUpMonitor {
  type: 'ssl' | 'domain'
  target: string
}

// The same character set the tools API accepts as a hostname (toolHost in
// apps/api/internal/handler/tools.go), with at least one dot.
const hostnamePattern = /^[a-z0-9]([a-z0-9.-]*[a-z0-9])?$/

// Reads ?monitor=<host>&type=ssl|domain off the sign-up URL; anything that
// isn't a hostname or a known type reads as no monitor, so a hand-edited
// link falls back to a plain sign-up.
export function readSignUpMonitor(query: LocationQuery): SignUpMonitor | null {
  const { monitor, type } = query
  if (typeof monitor !== 'string' || (type !== 'ssl' && type !== 'domain')) return null
  const target = monitor.trim().toLowerCase()
  if (target.length > 253 || !target.includes('.') || !hostnamePattern.test(target)) return null
  return { type, target }
}

// What the sign-up form says it will watch.
export function signUpMonitorLabel(m: SignUpMonitor): string {
  return m.type === 'ssl' ? `the SSL certificate of ${m.target}` : `the domain ${m.target}`
}

// The sign-up link under a checker's result.
export function signUpMonitorLink(m: SignUpMonitor): RouteLocationRaw {
  return { path: '/sign-up', query: { monitor: m.target, type: m.type } }
}

// Creates the monitor with the org's default channels and returns its page;
// on any failure, the dashboard, since the account itself is already made.
export async function createSignUpMonitor(m: SignUpMonitor): Promise<RouteLocationRaw> {
  try {
    if (m.type === 'ssl') {
      const created = await monitorsApi.createSSL({ name: m.target, hostname: m.target })
      return { name: 'ssl-monitor-detail', params: { id: created.id } }
    }
    const created = await monitorsApi.createDomain({ name: m.target, domain: m.target })
    return { name: 'domain-monitor-detail', params: { id: created.id } }
  } catch {
    return { name: 'dashboard' }
  }
}
