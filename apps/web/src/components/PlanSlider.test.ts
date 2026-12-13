import { describe, expect, it } from 'vitest'
import { createSSRApp, nextTick } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { renderToString } from 'vue/server-renderer'
import { mount } from '@vue/test-utils'
import PlanSlider from './PlanSlider.vue'

// The plan table under the slider links to sign-up.
const router = () =>
  createRouter({ history: createMemoryHistory(), routes: [{ path: '/:p(.*)', component: {} }] })

describe('PlanSlider', () => {
  // Radix renders a hidden number input holding the stop's index (2) when it
  // has no element to look for a form in, as on the server: the prerendered
  // page would carry that stray number next to "30 monitors → Solo".
  it('prerenders the label and a still track, without the stop index', async () => {
    const html = await renderToString(createSSRApp(PlanSlider).use(router()))

    expect(html).not.toContain('<input')
    expect(html).not.toContain('role="slider"')
    expect(html).toMatch(/>30<\/span> monitors → <span[^>]*>Solo</)
    expect(html).toMatch(/data-testid="plan-slider-still" aria-hidden="true"/)
  })

  it("prices the plan that fits beside its name", async () => {
    const wrapper = mount(PlanSlider, { global: { plugins: [router()] } })
    await nextTick()

    expect(wrapper.find('[data-testid="plan-slider-price"]').text()).toBe('· $9/mo')
  })

  it('becomes a working slider once mounted', async () => {
    const wrapper = mount(PlanSlider, { global: { plugins: [router()] } })
    await nextTick()

    expect(wrapper.find('[role="slider"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="plan-slider-still"]').exists()).toBe(false)
  })

  // Plan names and prices line up across the header, whichever descriptions wrap.
  it("tops the plan table's header cells, so names and prices line up", () => {
    const wrapper = mount(PlanSlider, { global: { plugins: [router()] } })

    expect(wrapper.find('thead tr').classes()).toContain('align-top')
  })

  // Phones hide the table's descriptions and buttons; the plan that fits
  // keeps both under it, and the handle is named and big enough to tap.
  it('gives phones the fitting plan\'s description and button under the table', async () => {
    const wrapper = mount(PlanSlider, { global: { plugins: [router()] } })
    await nextTick()

    const cta = wrapper.find('[data-testid="plan-phone-cta"]')
    expect(cta.classes()).toContain('sm:hidden')
    expect(cta.text()).toContain('Solo:')
    expect(cta.find('a').text()).toBe('Choose Solo')
    const thumb = wrapper.find('[role="slider"]')
    expect(thumb.attributes('aria-label')).toBe('Monitors you need')
    expect(thumb.classes()).toContain('h-6')
  })
})
