import { describe, expect, it } from 'vitest'
import { activeSectionIndex } from './activeSection'

describe('activeSectionIndex', () => {
  it('marks the first section before any has reached the line', () => {
    expect(activeSectionIndex([300, 900, 1500], 120, false)).toBe(0)
  })

  it('marks the last section whose top has reached the line', () => {
    expect(activeSectionIndex([-800, -100, 120, 700], 120, false)).toBe(2)
  })

  it('keeps a section marked while its top is above the line and the next is below', () => {
    expect(activeSectionIndex([-2000, 121], 120, false)).toBe(0)
  })

  it('marks the last section at the end of the page', () => {
    expect(activeSectionIndex([-900, -300, 400], 120, true)).toBe(2)
  })

  it('marks nothing on a page without sections', () => {
    expect(activeSectionIndex([], 120, false)).toBe(-1)
  })
})
