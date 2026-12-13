import { describe, expect, it } from 'vitest'
import {
  cleanTarget,
  intentLabel,
  intentQuery,
  normalizeHost,
  parseMonitorIntent,
  prefillTarget,
} from './monitorIntent'

describe('normalizeHost', () => {
  it('keeps only the hostname of what a visitor typed', () => {
    expect(normalizeHost('https://Example.com:443/path?q=1#x')).toBe('example.com')
    expect(normalizeHost('  sub.example.co.uk.  ')).toBe('sub.example.co.uk')
  })

  it('refuses what is not a hostname', () => {
    expect(normalizeHost('<script>')).toBe('')
    expect(normalizeHost('exa mple.com')).toBe('')
    expect(normalizeHost('localhost')).toBe('')
    expect(normalizeHost('-example.com')).toBe('')
  })
})

describe('cleanTarget', () => {
  it('collapses the spaces of a cron expression and keeps it', () => {
    expect(cleanTarget('cron', ' 0  3 * * 1-5 ')).toBe('0 3 * * 1-5')
    expect(cleanTarget('cron', '@daily')).toBe('@daily')
  })

  it('refuses a cron expression with characters a schedule never has', () => {
    expect(cleanTarget('cron', '0 3 * * * <b>')).toBe('')
  })

  it('refuses a target longer than a hostname can be', () => {
    expect(cleanTarget('ssl', 'a'.repeat(254))).toBe('')
  })
})

describe('parseMonitorIntent', () => {
  it('reads the type and target a checker hands off', () => {
    expect(parseMonitorIntent({ monitor: 'domain', target: 'Example.com' })).toEqual({
      type: 'domain',
      target: 'example.com',
    })
  })

  it('reads an uptime hand-off as a full URL', () => {
    const uptime = (target: string) => parseMonitorIntent({ monitor: 'uptime', target })?.target
    expect(uptime('Example.com')).toBe('https://example.com')
    expect(uptime('example.com/health?full=1#top')).toBe('https://example.com/health?full=1')
    expect(uptime('http://api.example.com:8443/')).toBe('http://api.example.com:8443')
    expect(uptime('  https://example.com/  ')).toBe('https://example.com')
    expect(uptime('localhost')).toBeUndefined()
    expect(uptime('ftp://example.com')).toBeUndefined()
    expect(uptime('https://user@example.com')).toBeUndefined()
    expect(uptime('not a url')).toBeUndefined()
    expect(uptime(`https://example.com/${'a'.repeat(2048)}`)).toBeUndefined()
  })

  it('returns null for an unknown type, an empty target or no query', () => {
    expect(parseMonitorIntent({ monitor: 'port', target: 'example.com' })).toBeNull()
    expect(parseMonitorIntent({ monitor: 'ssl', target: '' })).toBeNull()
    expect(parseMonitorIntent({})).toBeNull()
    expect(parseMonitorIntent(undefined)).toBeNull()
  })

  it('takes the first value of a repeated parameter', () => {
    expect(parseMonitorIntent({ monitor: ['dns', 'ssl'], target: ['a.com', 'b.com'] })).toEqual({
      type: 'dns',
      target: 'a.com',
    })
  })
})

describe('intentQuery and prefillTarget', () => {
  it('round-trips an intent through a query', () => {
    const intent = { type: 'cron' as const, target: '*/5 * * * *' }
    expect(intentQuery(intent)).toEqual({ monitor: 'cron', target: '*/5 * * * *' })
    expect(intentQuery(null)).toEqual({})
    expect(prefillTarget('cron', { target: '*/5 * * * *' })).toBe('*/5 * * * *')
    expect(prefillTarget('ssl', undefined)).toBe('')
  })
})

describe('intentLabel', () => {
  it('names what the first step will watch', () => {
    expect(intentLabel({ type: 'ssl', target: 'a.com' })).toBe('Watch the SSL certificate of a.com')
    expect(intentLabel({ type: 'domain', target: 'a.com' })).toBe('Watch the registration of a.com')
    expect(intentLabel({ type: 'dns', target: 'a.com' })).toBe('Watch the DNS records of a.com')
    expect(intentLabel({ type: 'cron', target: '@daily' })).toBe('Watch a job that runs on @daily')
  })
})
