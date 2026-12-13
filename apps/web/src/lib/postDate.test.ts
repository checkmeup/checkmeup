import { describe, expect, it } from 'vitest'
import { isoPostDate } from './postDate'
import { postsMeta } from '@/blog/posts'

describe('isoPostDate', () => {
  it('turns a post date into an ISO date, whatever the timezone', () => {
    expect(isoPostDate('December 12, 2026')).toBe('2026-12-12')
    expect(isoPostDate('July 4, 2026')).toBe('2026-07-04')
  })

  it('returns null for a date in another shape', () => {
    expect(isoPostDate('2026-12-12')).toBeNull()
    expect(isoPostDate('Smarch 3, 2026')).toBeNull()
    expect(isoPostDate('December 32, 2026')).toBeNull()
  })

  it('reads every post date', () => {
    for (const meta of postsMeta) expect(isoPostDate(meta.date), meta.slug).not.toBeNull()
  })
})
