import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import PingSimulator from './PingSimulator.vue'

function strip(wrapper: ReturnType<typeof mount>) {
  return wrapper.find(
    '[role="img"][aria-label$="checks failed"], [role="img"][aria-label$="all passed"]',
  )
}

describe('PingSimulator', () => {
  it('starts on a passing ping: the terminal shows it, every day passes and no alert is out', () => {
    const wrapper = mount(PingSimulator)

    expect(wrapper.find('[data-testid="ping-status"]').text()).toContain('03:00:04')
    expect(strip(wrapper).attributes('aria-label')).toBe('Last 90 checks all passed')
    const standby = wrapper.find('[data-testid="standby"]')
    expect(standby.attributes('aria-hidden')).toBe('false')
    expect(standby.text()).toContain('No alert fired · standing by for 03:00 UTC')
    expect(wrapper.find('[data-testid="alert"]').attributes('aria-hidden')).toBe('true')
  })

  it("on a missed ping, turns the terminal status down, tonight's day red and sends the Telegram alert", async () => {
    const wrapper = mount(PingSimulator)

    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Missed +18s'))!
      .trigger('click')

    const status = wrapper.find('[data-testid="ping-status"]')
    expect(status.text()).toContain('03:00 + 5 min grace, no ping')
    expect(status.attributes('class')).toContain('var(--status-down)')
    expect(strip(wrapper).attributes('aria-label')).toBe('1 of the last 90 checks failed')
    const ticks = strip(wrapper).findAll('span')
    expect(ticks[89].attributes('style')).toContain('var(--status-down)')
    const alert = wrapper.find('[data-testid="alert"]')
    expect(alert.attributes('aria-hidden')).toBe('false')
    expect(wrapper.find('[data-testid="standby"]').attributes('aria-hidden')).toBe('true')
    expect(alert.text()).toContain('nightly-backup missed its ping')
    expect(alert.text()).toContain('via Telegram')
    expect(wrapper.text()).toContain('Expected at 03:05 UTC · missed by 18s')
  })

  it('names every day of its strip, for the tooltip on hover', () => {
    const wrapper = mount(PingSimulator)

    const ticks = strip(wrapper).findAll('span')
    expect(ticks).toHaveLength(90)
    expect(ticks.every((t) => t.attributes('aria-label'))).toBe(true)
  })

  it('copies the crontab line, curl included', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    vi.stubGlobal('navigator', { ...navigator, clipboard: { writeText } })
    const wrapper = mount(PingSimulator)

    const copy = wrapper.find('button[aria-label="Copy the crontab line"]')
    await copy.trigger('click')
    await flushPromises()

    expect(writeText).toHaveBeenCalledWith(
      '0 3 * * * /opt/backup.sh && curl -fsS checkmeup.net/ping/k7f2c9',
    )
    expect(copy.text()).toBe('Copied')
  })

  // Both layers fill one grid cell, so the sandbox takes the taller one's
  // height at any width, whichever is showing.
  it('stacks the standby note and the alert in one cell, fading out the one not shown', async () => {
    const wrapper = mount(PingSimulator)
    const standby = () => wrapper.find('[data-testid="standby"]')
    const alert = () => wrapper.find('[data-testid="alert"]')

    for (const layer of [standby(), alert()])
      expect(layer.classes()).toEqual(expect.arrayContaining(['col-start-1', 'row-start-1']))
    expect(alert().classes()).toEqual(expect.arrayContaining(['opacity-0', 'pointer-events-none']))
    expect(standby().classes()).toContain('opacity-100')

    await wrapper
      .findAll('button')
      .find((b) => b.text().includes('Missed +18s'))!
      .trigger('click')
    expect(standby().classes()).toEqual(
      expect.arrayContaining(['opacity-0', 'pointer-events-none']),
    )
    expect(alert().classes()).toContain('opacity-100')
  })
})

afterEach(() => {
  vi.unstubAllGlobals()
})
