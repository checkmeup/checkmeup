import { describe, expect, it } from 'vitest'
import { daysLeftColor, thresholdsLabel } from './expiryThresholds'

describe('thresholdsLabel', () => {
  it('reads a preset as days before expiry and marks the default', () => {
    expect(thresholdsLabel([14, 7, 3], [14, 7, 3])).toBe('14, 7 and 3 days before (default)')
    expect(thresholdsLabel([30, 14, 7], [14, 7, 3])).toBe('30, 14 and 7 days before')
    expect(thresholdsLabel([7, 3, 1], [30, 14, 7])).toBe('7, 3 and 1 day before')
  })
})

describe('daysLeftColor', () => {
  it("follows the monitor's status, not a fixed number of days", () => {
    expect(daysLeftColor('up', 20)).toBeUndefined()
    expect(daysLeftColor('expiring_soon', 20)).toBe('var(--status-degraded)')
    expect(daysLeftColor('expired', -1)).toBe('var(--status-down)')
    expect(daysLeftColor('error', -2)).toBe('var(--status-down)')
  })
})
