import { beforeEach, describe, expect, it } from 'vitest'
import { lastSignIn, lastUsedFirst, rememberSignIn } from './lastSignIn'

describe('lastSignIn', () => {
  beforeEach(() => localStorage.clear())

  it('remembers how this browser last signed in', () => {
    expect(lastSignIn()).toBeNull()
    rememberSignIn('github')
    expect(lastSignIn()).toBe('github')
    rememberSignIn('email')
    expect(lastSignIn()).toBe('email')
  })

  it('ignores a value it did not write', () => {
    localStorage.setItem('last_sign_in', 'facebook')
    expect(lastSignIn()).toBeNull()
  })
})

describe('lastUsedFirst', () => {
  it('puts the last used provider first and keeps the rest in order', () => {
    expect(lastUsedFirst(['google', 'github'], 'github')).toEqual(['github', 'google'])
    expect(lastUsedFirst(['google', 'github'], 'email')).toEqual(['google', 'github'])
    expect(lastUsedFirst(['google', 'github'], null)).toEqual(['google', 'github'])
  })
})
