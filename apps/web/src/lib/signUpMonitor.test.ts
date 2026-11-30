import { describe, expect, it } from 'vitest'
import type { LocationQuery } from 'vue-router'
import { readSignUpMonitor, signUpMonitorLink } from './signUpMonitor'

describe('readSignUpMonitor', () => {
  it('reads a hostname and its monitor type, lowercased', () => {
    expect(readSignUpMonitor({ monitor: ' Example.COM ', type: 'domain' })).toEqual({
      type: 'domain',
      target: 'example.com',
    })
    expect(readSignUpMonitor({ monitor: 'www.example.com', type: 'ssl' })).toEqual({
      type: 'ssl',
      target: 'www.example.com',
    })
  })

  it('reads anything else as no monitor', () => {
    const queries: LocationQuery[] = [
      {},
      { monitor: 'example.com' },
      { monitor: 'example.com', type: 'dns' },
      { monitor: 'localhost', type: 'ssl' },
      { monitor: 'https://example.com', type: 'ssl' },
      { monitor: '-example.com', type: 'domain' },
      { monitor: `${'a'.repeat(250)}.com`, type: 'domain' },
      { monitor: ['example.com'], type: 'domain' },
    ]
    for (const query of queries) {
      expect(readSignUpMonitor(query)).toBeNull()
    }
  })
})

describe('signUpMonitorLink', () => {
  it('links to sign-up with the monitor in the query', () => {
    expect(signUpMonitorLink({ type: 'ssl', target: 'example.com' })).toEqual({
      path: '/sign-up',
      query: { monitor: 'example.com', type: 'ssl' },
    })
  })
})
