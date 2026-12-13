import { describe, expect, it } from 'vitest'
import {
  nextAfterTerms,
  providerErrorMessage,
  providerStartUrl,
  withoutProviderError,
} from './providerSignIn'

describe('providerStartUrl', () => {
  it('carries the monitor hand-off and the plan to the start route', () => {
    expect(
      providerStartUrl('google', { monitor: 'uptime', target: 'https://a.com/x?y=1', plan: 'solo', other: 'z' }),
    ).toBe('/api/v1/auth/oauth/google/start?monitor=uptime&target=https%3A%2F%2Fa.com%2Fx%3Fy%3D1&plan=solo')
  })

  it('names sign-up as the page to come back to', () => {
    expect(providerStartUrl('github', { plan: 'solo' }, 'sign-up')).toBe(
      '/api/v1/auth/oauth/github/start?plan=solo&from=sign-up',
    )
  })

  it('adds no query when there is no hand-off', () => {
    expect(providerStartUrl('github', {})).toBe('/api/v1/auth/oauth/github/start')
  })
})

describe('providerErrorMessage', () => {
  it('names the provider whose email is unverified', () => {
    expect(providerErrorMessage({ oauth_error: 'no_verified_email', provider: 'github' })).toBe(
      'Your GitHub account has no verified email. Verify one there, or sign up with email and password.',
    )
  })

  it('says a sign-in that failed or was cancelled did not finish', () => {
    expect(providerErrorMessage({ oauth_error: 'failed', provider: 'google' })).toBe(
      "Signing in with Google didn't finish. Try again.",
    )
  })

  it('explains an email already linked to another account of the provider', () => {
    expect(providerErrorMessage({ oauth_error: 'identity_conflict', provider: 'google' })).toBe(
      'The account with this email is linked to another Google account. Continue with that one.',
    )
  })

  it('says nothing without an error', () => {
    expect(providerErrorMessage({})).toBe('')
  })
})

describe('withoutProviderError', () => {
  it('drops the error and keeps the hand-off', () => {
    expect(withoutProviderError({ oauth_error: 'failed', provider: 'google', plan: 'solo' })).toEqual({
      plan: 'solo',
    })
  })
})

describe('nextAfterTerms', () => {
  it('goes on to an app path', () => {
    expect(nextAfterTerms({ next: '/auth/complete?new=google' })).toBe('/auth/complete?new=google')
  })

  it('refuses another site and falls back to the dashboard', () => {
    expect(nextAfterTerms({ next: '//evil.example' })).toBe('/dashboard')
    expect(nextAfterTerms({ next: 'https://evil.example' })).toBe('/dashboard')
    expect(nextAfterTerms({})).toBe('/dashboard')
  })
})
