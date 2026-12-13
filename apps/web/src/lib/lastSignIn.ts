import { isProvider, type Provider } from '@/lib/providerSignIn'

// How this browser last signed in (critique F8): the sign-in page marks that
// provider "Last used" and puts it first, so a returning visitor needn't
// remember whether they used Google, GitHub or a password. A preference kept
// on the device, not tracking: nothing leaves the browser.
export type SignInMethod = Provider | 'email'

const STORAGE_KEY = 'last_sign_in'

export function rememberSignIn(method: SignInMethod): void {
  try {
    localStorage.setItem(STORAGE_KEY, method)
  } catch {
    // Storage off (private mode, a full quota): nothing to remember.
  }
}

export function lastSignIn(): SignInMethod | null {
  try {
    const value = localStorage.getItem(STORAGE_KEY)
    return value === 'email' || isProvider(value) ? value : null
  } catch {
    return null
  }
}

// The providers with the last used one first, the rest in their own order.
export function lastUsedFirst(providers: readonly Provider[], last: SignInMethod | null): Provider[] {
  return [...providers].sort((a, b) => Number(b === last) - Number(a === last))
}
