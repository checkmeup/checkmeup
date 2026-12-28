// What a free checker or the homepage hero hands to sign-up: the monitor type
// and the host, URL or cron expression the visitor just typed, so the first monitor after the
// account is one click instead of a blank form (Inbox "Free checker visitors
// don't sign up"). It travels as `?monitor=<type>&target=<value>` from the
// checker to /sign-up (or /sign-in) and on to the dashboard, and as
// `?target=<value>` to the monitor's create form.
import type { LocationQuery, LocationQueryRaw } from 'vue-router'

export type IntentType = 'ssl' | 'domain' | 'dns' | 'cron' | 'uptime'

export interface MonitorIntent {
  type: IntentType
  target: string
}

const intentTypes: readonly IntentType[] = ['ssl', 'domain', 'dns', 'cron', 'uptime']

// The longest a hostname can be; a cron expression is far shorter. A URL may
// be longer, up to what browsers and the uptime form keep.
const MAX_TARGET = 253
const MAX_URL = 2048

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

// What a URL field (the hero's, the dashboard's) says when normalizeUrl
// refuses what was typed.
export const NOT_A_URL = 'Type a website address, like yourclient.com.'

// normalizeUrl keeps an http(s) URL whose host is a dotted hostname, adding
// https:// when the visitor left the scheme out: "Example.com/health" becomes
// "https://example.com/health". It drops the fragment and a bare trailing
// slash, and returns '' for anything else.
export function normalizeUrl(raw: string): string {
  let text = raw.trim()
  if (!text || text.length > MAX_URL || /\s/.test(text)) return ''
  if (!/^[a-z][a-z0-9+.-]*:\/\//i.test(text)) text = `https://${text}`
  let url: URL
  try {
    url = new URL(text)
  } catch {
    return ''
  }
  if (url.protocol !== 'http:' && url.protocol !== 'https:') return ''
  if (url.username || url.password) return ''
  const host = url.hostname.replace(/\.$/, '')
  if (!host.includes('.') || !hostnamePattern.test(host)) return ''
  const path = url.pathname === '/' ? '' : url.pathname
  return `${url.protocol}//${host}${url.port ? `:${url.port}` : ''}${path}${url.search}`
}

// cleanTarget returns the target as the create form should take it, or ''
// when it isn't one.
export function cleanTarget(type: IntentType, raw: string): string {
  if (type === 'uptime') return normalizeUrl(raw)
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
    case 'uptime':
      return `Watch ${intent.target}`
  }
}
