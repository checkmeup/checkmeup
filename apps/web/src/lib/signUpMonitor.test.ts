import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/api/monitors', () => ({
  monitorsApi: { createSSL: vi.fn(), createDomain: vi.fn(), createUptime: vi.fn() },
}))

import { monitorsApi } from '@/api/monitors'
import { createSignUpMonitor, createsOnSignUp, signUpMonitorPromise } from './signUpMonitor'

describe('createsOnSignUp', () => {
  it('creates an SSL or domain monitor, and leaves DNS and cron to the dashboard', () => {
    expect(createsOnSignUp({ type: 'ssl', target: 'example.com' })).toBe(true)
    expect(createsOnSignUp({ type: 'domain', target: 'example.com' })).toBe(true)
    expect(createsOnSignUp({ type: 'dns', target: 'example.com' })).toBe(false)
    expect(createsOnSignUp({ type: 'cron', target: '0 * * * *' })).toBe(false)
  })

  it("creates the hero's uptime monitor too", () => {
    expect(createsOnSignUp({ type: 'uptime', target: 'https://example.com' })).toBe(true)
  })
})

describe('signUpMonitorPromise', () => {
  it('says what it will watch and when it emails', () => {
    expect(signUpMonitorPromise({ type: 'ssl', target: 'example.com' })).toBe(
      "We'll watch the SSL certificate of example.com and email you before it expires.",
    )
    expect(signUpMonitorPromise({ type: 'domain', target: 'example.com' })).toBe(
      "We'll watch the domain example.com and email you before it expires.",
    )
    expect(signUpMonitorPromise({ type: 'uptime', target: 'https://example.com' })).toBe(
      "We'll check https://example.com every 5 minutes and email you if it goes down; add Telegram or Slack any time.",
    )
  })
})

describe('createSignUpMonitor', () => {
  beforeEach(() => vi.clearAllMocks())

  it('opens the created monitor', async () => {
    vi.mocked(monitorsApi.createDomain).mockResolvedValue({ id: 'd1' } as never)
    await expect(createSignUpMonitor({ type: 'domain', target: 'example.com' })).resolves.toEqual({
      name: 'domain-monitor-detail',
      params: { id: 'd1' },
    })
    expect(monitorsApi.createDomain).toHaveBeenCalledWith({
      name: 'example.com',
      domain: 'example.com',
    })
  })

  it('creates an uptime monitor every 5 minutes from a URL', async () => {
    vi.mocked(monitorsApi.createUptime).mockResolvedValue({ id: 'u1' } as never)
    await expect(
      createSignUpMonitor({ type: 'uptime', target: 'https://example.com/health' }),
    ).resolves.toEqual({ name: 'uptime-monitor-detail', params: { id: 'u1' } })
    expect(monitorsApi.createUptime).toHaveBeenCalledWith(
      expect.objectContaining({
        name: 'example.com/health',
        url: 'https://example.com/health',
        intervalMins: 5,
        httpMethod: 'GET',
        acceptedStatusCodes: [200],
      }),
    )
    // Left out, so the API attaches the org's default channels; an empty list attaches none.
    expect(vi.mocked(monitorsApi.createUptime).mock.calls[0]![0]).not.toHaveProperty('channelIds')
  })

  it('falls back to the dashboard with the hand-off when the monitor cannot be created', async () => {
    vi.mocked(monitorsApi.createSSL).mockRejectedValue(new Error('nope'))
    await expect(createSignUpMonitor({ type: 'ssl', target: 'example.com' })).resolves.toEqual({
      name: 'dashboard',
      query: { monitor: 'ssl', target: 'example.com' },
    })
  })
})
