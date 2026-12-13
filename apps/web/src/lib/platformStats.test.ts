import { describe, expect, it } from 'vitest'
import { statsLine } from './platformStats'

describe('statsLine', () => {
  it('shows only the totals above their thresholds', () => {
    expect(statsLine({ monitors: 9, pings30d: 0, checks30d: 2_100_000, incidents30d: 7 })).toBe(
      '2,100,000 checks across Checkmeup in the last 30 days',
    )
  })

  it('joins every total once they are all big enough', () => {
    expect(
      statsLine({ monitors: 1200, pings30d: 154_000, checks30d: 2_100_000, incidents30d: 1340 }),
    ).toBe(
      '2,100,000 checks · 154,000 cron pings · 1,340 outages caught across Checkmeup in the last 30 days · 1,200 monitors running now',
    )
  })

  // 59,884 checks in 30 days, production's count on 2026-12-13, is about
  // one a minute for the whole service: too small to show.
  it('is null when nothing is big enough, even with many monitors', () => {
    expect(
      statsLine({ monitors: 5000, pings30d: 99_999, checks30d: 59_884, incidents30d: 999 }),
    ).toBeNull()
  })
})
