// What a free checker hands to sign-up: the monitor type and the host or
// cron expression the visitor just checked, so the first monitor after the
// account is one click instead of a blank form (Inbox "Free checker visitors
// don't sign up"). It travels as `?monitor=<type>&target=<value>` from the
// checker to /sign-up (or /sign-in) and on to the dashboard, and as
// `?target=<value>` to the monitor's create form.
import type { LocationQuery, LocationQueryRaw } from 'vue-router'

export type IntentType = 'ssl' | 'domain' | 'dns' | 'cron'

export interface MonitorIntent {
  type: IntentType
  target: string
}

const intentTypes: readonly IntentType[] = ['ssl', 'domain', 'dns', 'cron']

// The longest a hostname can be; a cron expression is far shorter.
const MAX_TARGET = 253

function first(value: LocationQuery[string] | undefined): string {
  if (Array.isArray(value)) return value[0] ?? ''
  return value ?? ''
}

// The same character set the tools API accepts as a hostname (toolHost in
// apps/api/internal/handler/tools.go), with at least one dot.
const hostnamePattern = /^[a-z0-9]([a-z0-9.-]*[a-z0-9])?$/

// normalizeHost keeps only the hostname from what a visitor may type into a
// checker: "https://Example.com:443/path" becomes "example.com".
export function normalizeHost(raw: string): string {
  let host = raw.trim().toLowerCase()
  host = host.replace(/^[a-z][a-z0-9+.-]*:\/\//, '')
  host = host.split(/[/?#]/, 1)[0] ?? ''
  host = host.replace(/:\d+$/, '').replace(/\.$/, '')
  return host.includes('.') && hostnamePattern.test(host) ? host : ''
}

// cleanTarget returns the target as the create form should take it, or ''
// when it isn't one.
export function cleanTarget(type: IntentType, raw: string): string {
  if (raw.length > MAX_TARGET) return ''
  if (type === 'cron') {
    const expr = raw.trim().replace(/\s+/g, ' ')
    return /^[\w*/,\-? @#]+$/.test(expr) ? expr : ''
  }
  return normalizeHost(raw)
}

export function parseMonitorIntent(query: LocationQuery | undefined): MonitorIntent | null {
  if (!query) return null
  const type = first(query.monitor) as IntentType
  if (!intentTypes.includes(type)) return null
  const target = cleanTarget(type, first(query.target))
  return target ? { type, target } : null
}

export function intentQuery(intent: MonitorIntent | null): LocationQueryRaw {
  return intent ? { monitor: intent.type, target: intent.target } : {}
}

// prefillTarget reads a create form's `?target=` for one monitor type.
export function prefillTarget(type: IntentType, query: LocationQuery | undefined): string {
  return query ? cleanTarget(type, first(query.target)) : ''
}

// What the first onboarding step offers to monitor.
export function intentLabel(intent: MonitorIntent): string {
  switch (intent.type) {
    case 'ssl':
      return `Watch the SSL certificate of ${intent.target}`
    case 'domain':
      return `Watch the registration of ${intent.target}`
    case 'dns':
      return `Watch the DNS records of ${intent.target}`
    case 'cron':
      return `Watch a job that runs on ${intent.target}`
  }
}
