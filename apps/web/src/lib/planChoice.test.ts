import { describe, expect, it } from 'vitest'
import { parsePlanChoice, planSignUpLink } from './planChoice'

describe('planSignUpLink', () => {
  it('carries a paid plan to sign-up by its lower-case key', () => {
    expect(planSignUpLink('Solo')).toEqual({ path: '/sign-up', query: { plan: 'solo' } })
    expect(planSignUpLink('Enterprise')).toEqual({
      path: '/sign-up',
      query: { plan: 'enterprise' },
    })
  })

  it('sends Hobby, which every account starts on, to a bare sign-up', () => {
    expect(planSignUpLink('Hobby')).toBe('/sign-up')
  })
})

describe('parsePlanChoice', () => {
  it('reads a paid plan from the query', () => {
    expect(parsePlanChoice({ plan: 'startup' })).toBe('startup')
  })

  it('ignores Hobby, an unknown plan, a list or no plan at all', () => {
    expect(parsePlanChoice({ plan: 'hobby' })).toBeNull()
    expect(parsePlanChoice({ plan: 'gold' })).toBeNull()
    expect(parsePlanChoice({ plan: ['solo'] })).toBeNull()
    expect(parsePlanChoice({})).toBeNull()
  })
})
