import type { LocationQuery, RouteLocationRaw } from 'vue-router'

// A paid plan picked on a public page, carried through sign-up so the new
// account lands on that plan's checkout (BillingView's ?upgrade=<plan>)
// rather than on a bare form that has forgotten the choice. Every account
// starts on Hobby; Hobby itself needs no hand-off.
export type PaidPlan = 'solo' | 'startup' | 'enterprise'

const paidPlans: readonly PaidPlan[] = ['solo', 'startup', 'enterprise']

// The sign-up link under a plan, by its display name ("Solo").
export function planSignUpLink(name: string): RouteLocationRaw {
  const plan = name.toLowerCase()
  return (paidPlans as readonly string[]).includes(plan)
    ? { path: '/sign-up', query: { plan } }
    : '/sign-up'
}

// The paid plan a sign-up link carries, if it names one.
export function parsePlanChoice(query: LocationQuery): PaidPlan | null {
  const plan = query.plan
  return typeof plan === 'string' && (paidPlans as readonly string[]).includes(plan)
    ? (plan as PaidPlan)
    : null
}
