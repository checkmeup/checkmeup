import { afterEach, describe, expect, it } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import CheckStrip from './CheckStrip.vue'

enableAutoUnmount(afterEach)

const checks = Array.from({ length: 90 }, (_, i) => ({ ok: true, label: `day ${i}` }))

describe('CheckStrip', () => {
  it("shows a tick's label in a tooltip when the tick is hovered or focused", async () => {
    const wrapper = mount(CheckStrip, { attachTo: document.body, props: { checks } })

    await wrapper.findAll('span')[89].trigger('focus')
    await flushPromises()

    expect(document.body.textContent).toContain('day 89')
    expect(document.body.textContent).not.toContain('day 88')
  })

  it('names each labelled tick for screen readers, and leaves an unlabelled one unnamed', () => {
    const ticks = mount(CheckStrip, {
      props: { checks: [{ ok: true, label: 'day 0' }, { ok: true }] },
    }).findAll('span')

    expect(ticks[0].attributes('aria-label')).toBe('day 0')
    expect(ticks[1].attributes('aria-label')).toBeUndefined()
  })

  it('hides all but the newest narrowLast ticks on narrow screens', () => {
    const ticks = mount(CheckStrip, { props: { checks, narrowLast: 30 } }).findAll('span')

    expect(ticks.filter((t) => t.classes('max-sm:hidden'))).toHaveLength(60)
    expect(ticks[59].classes()).toContain('max-sm:hidden')
    expect(ticks[60].classes()).not.toContain('max-sm:hidden')
  })

  it('hides nothing without narrowLast', () => {
    const ticks = mount(CheckStrip, { props: { checks } }).findAll('span')

    expect(ticks.some((t) => t.classes('max-sm:hidden'))).toBe(false)
  })
})
