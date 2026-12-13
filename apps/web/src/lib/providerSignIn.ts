import type { LocationQuery } from 'vue-router'

// Google and GitHub sign-in (PRD accounts, ADR auth). The sign-in and sign-up
// pages link to the API's start route, which carries the sign-up's hand-off
// through the provider and back to /auth/complete.

export type Provider = 'google' | 'github'

export const providerLabels: Record<Provider, string> = { google: 'Google', github: 'GitHub' }

export function isProvider(value: unknown): value is Provider {
  return value === 'google' || value === 'github'
}

const handoffKeys = ['monitor', 'target', 'plan'] as const

// The API route that sends the visitor to the provider, with the page's
// monitor hand-off or plan, if any, and, from sign-up, the page to come back
// to should the sign-in fail.
export function providerStartUrl(
  provider: Provider,
  query: LocationQuery,
  from?: 'sign-up',
): string {
  const params = new URLSearchParams()
  for (const key of handoffKeys) {
    const value = query[key]
    if (typeof value === 'string' && value !== '') params.set(key, value)
  }
  if (from) params.set('from', from)
  const qs = params.toString()
  return `/api/v1/auth/oauth/${provider}/start${qs ? `?${qs}` : ''}`
}

// What the sign-in page says when a provider sign-in came back refused.
export function providerErrorMessage(query: LocationQuery): string {
  const code = query.oauth_error
  if (typeof code !== 'string') return ''
  const label = isProvider(query.provider) ? providerLabels[query.provider] : 'the provider'
  if (code === 'no_verified_email') {
    return `Your ${label} account has no verified email. Verify one there, or sign up with email and password.`
  }
  if (code === 'identity_conflict') {
    return `The account with this email is linked to another ${label} account. Continue with that one.`
  }
  return `Signing in with ${label} didn't finish. Try again.`
}

// The page's query without a provider error, for replacing the URL once the
// error is shown, so a refresh or a bookmark doesn't show it again (F7).
export function withoutProviderError(query: LocationQuery): LocationQuery {
  const { oauth_error: _error, provider: _provider, ...rest } = query
  return rest
}

// Where the terms page goes once accepted: the page the visitor was headed
// for, if it is one of the app's own paths, or the dashboard.
export function nextAfterTerms(query: LocationQuery): string {
  const next = query.next
  return typeof next === 'string' && next.startsWith('/') && !next.startsWith('//')
    ? next
    : '/dashboard'
}
