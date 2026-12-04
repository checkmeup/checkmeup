import { afterEach, describe, expect, it, vi } from 'vitest'
import { countFunnelStep } from './funnel'

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('countFunnelStep', () => {
  it('posts the step, and the checker for a checker click, to /api/v1/hit', () => {
    const sendBeacon = vi.fn(() => true)
    vi.stubGlobal('navigator', { sendBeacon })

    countFunnelStep('sign-up')
    countFunnelStep('checker-sign-up', 'domain')

    expect(sendBeacon.mock.calls).toEqual([
      ['/api/v1/hit?step=sign-up'],
      ['/api/v1/hit?step=checker-sign-up&tool=domain'],
    ])
  })

  it('does nothing where the browser has no sendBeacon', () => {
    vi.stubGlobal('navigator', {})
    expect(() => countFunnelStep('sign-up')).not.toThrow()
  })
})
