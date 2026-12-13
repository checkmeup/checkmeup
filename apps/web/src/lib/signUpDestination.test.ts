import { describe, expect, it, vi } from 'vitest'
import { signUpDestination } from './signUpDestination'

vi.mock('@/lib/signUpMonitor', () => ({
  createsOnSignUp: (i: { type: string }) => ['ssl', 'domain', 'uptime'].includes(i.type),
  createSignUpMonitor: vi.fn(async () => ({ name: 'uptime-monitor-detail', params: { id: 'm1' } })),
}))

describe('signUpDestination', () => {
  it('creates the monitor a hand-off names, after the form or a provider alike', async () => {
    expect(await signUpDestination({ monitor: 'uptime', target: 'https://a.com', plan: 'solo' })).toEqual({
      name: 'uptime-monitor-detail',
      params: { id: 'm1' },
    })
  })

  it("opens a paid plan's checkout when there is no monitor hand-off", async () => {
    expect(await signUpDestination({ plan: 'solo', new: 'google' })).toEqual({
      name: 'billing',
      query: { upgrade: 'solo' },
    })
  })

  it('goes to the dashboard otherwise', async () => {
    expect(await signUpDestination({})).toEqual({ name: 'dashboard', query: {} })
  })
})
