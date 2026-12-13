import type { LocationQuery, RouteLocationRaw } from 'vue-router'
import { intentQuery, parseMonitorIntent } from '@/lib/monitorIntent'
import { parsePlanChoice } from '@/lib/planChoice'
import { createSignUpMonitor, createsOnSignUp } from '@/lib/signUpMonitor'

// Where a new account goes from the sign-up's hand-off, whether it signed up
// with the form or through Google or GitHub (/auth/complete): an SSL, domain
// or uptime monitor is created first; a DNS host or cron expression goes to
// the dashboard's prefilled form; a paid plan, with no monitor hand-off, to
// its checkout; anything else to the dashboard.
export async function signUpDestination(query: LocationQuery): Promise<RouteLocationRaw> {
  const intent = parseMonitorIntent(query)
  if (intent && createsOnSignUp(intent)) return createSignUpMonitor(intent)
  const plan = parsePlanChoice(query)
  if (!intent && plan) return { name: 'billing', query: { upgrade: plan } }
  return { name: 'dashboard', query: intentQuery(intent) }
}
