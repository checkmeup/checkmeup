import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createSSRApp, nextTick } from 'vue'
import { renderToString } from 'vue/server-renderer'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import PingSimulator from './PingSimulator.vue'

function strip(wrapper: ReturnType<typeof mount>) {
  return wrapper.find(
    '[role="img"][aria-label$="had an outage"], [role="img"][aria-label^="No outage"]',
  )
}

// Radix syncs its pressed item from the prop on Vue's next tick, as a
// visitor's click always comes after: clicking before it would toggle the
// item onMounted just unpressed.
async function toggle(wrapper: ReturnType<typeof mount>, label: string) {
  await nextTick()
  await wrapper
    .findAll('button')
    .find((b) => b.text().includes(label))!
    .trigger('click')
}

function prefersReducedMotion(matches: boolean) {
  vi.stubGlobal('matchMedia', (query: string) => ({
    matches: matches && query === '(prefers-reduced-motion: reduce)',
  }))
}

// An IntersectionObserver the test drives: comeIntoView() reports the
// sandbox in view to every observer still watching.
let observers: { callback: IntersectionObserverCallback; disconnected: boolean }[] = []
class FakeIntersectionObserver {
  record: (typeof observers)[number]
  constructor(callback: IntersectionObserverCallback) {
    this.record = { callback, disconnected: false }
    observers.push(this.record)
  }
  observe() {}
  disconnect() {
    this.record.disconnected = true
  }
}
function comeIntoView() {
  for (const o of observers.filter((o) => !o.disconnected))
    o.callback(
      [{ isIntersecting: true } as IntersectionObserverEntry],
      {} as IntersectionObserver,
    )
}

enableAutoUnmount(afterEach)

beforeEach(() => {
  prefersReducedMotion(false)
  observers = []
  vi.stubGlobal('IntersectionObserver', FakeIntersectionObserver)
})

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe('PingSimulator', () => {
  // The prerendered page has no onMounted: its HTML shows the website's check
  // still running, the alert there but hidden, so the browser never takes
  // back an alert it showed.
  it('renders the website story first, its check still running, the alert hidden', async () => {
    const html = await renderToString(createSSRApp(PingSimulator))
    expect(html).toContain('14:32:00  checking...')
    expect(html).toMatch(/data-testid="standby" aria-hidden="false"/)
    expect(html).toMatch(/data-testid="alert" aria-hidden="true"/)
    expect(html).toContain('acme-shop.com is down')
  })

  it('waits for the sandbox to come into view, then lands the failure 1.2s later, once', async () => {
    vi.useFakeTimers()
    const wrapper = mount(PingSimulator)
    await wrapper.vm.$nextTick()

    const status = () => wrapper.find('[data-testid="ping-status"]')
    const alert = () => wrapper.find('[data-testid="alert"]')
    const today = () => strip(wrapper).findAll('span')[89]
    await vi.advanceTimersByTimeAsync(5000)
    expect(status().text()).toContain('checking...')
    expect(wrapper.find('[data-testid="standby"]').attributes('aria-hidden')).toBe('false')
    expect(alert().attributes('aria-hidden')).toBe('true')
    expect(alert().classes()).toEqual(expect.arrayContaining(['opacity-0', 'translate-y-1.5']))
    expect(today().attributes('style')).toContain('var(--tick-empty)')

    comeIntoView()
    await vi.advanceTimersByTimeAsync(1199)
    expect(status().text()).toContain('checking...')
    await vi.advanceTimersByTimeAsync(1)

    expect(status().text()).toContain('HTTP 503, again at 14:32:30 · down')
    expect(status().attributes('class')).toContain('var(--terminal-down)')
    expect(today().attributes('style')).toContain('var(--status-down)')
    expect(alert().attributes('aria-hidden')).toBe('false')
    expect(alert().classes()).toEqual(expect.arrayContaining(['opacity-100', 'translate-y-0']))
    expect(observers.every((o) => o.disconnected)).toBe(true)
  })

  it('shows the failure at once without IntersectionObserver', async () => {
    vi.stubGlobal('IntersectionObserver', undefined)
    const wrapper = mount(PingSimulator)
    await wrapper.vm.$nextTick()

    expect(wrapper.find('[data-testid="ping-status"]').text()).toContain('· down')
  })

  it('skips the replay for a visitor who prefers reduced motion', async () => {
    prefersReducedMotion(true)
    const wrapper = mount(PingSimulator)
    await wrapper.vm.$nextTick()

    expect(wrapper.find('[data-testid="ping-status"]').text()).toContain('· down')
    expect(wrapper.find('[data-testid="alert"]').attributes('aria-hidden')).toBe('false')
  })

  it('hands control to the visitor who clicks the toggle during the replay', async () => {
    vi.useFakeTimers()
    const wrapper = mount(PingSimulator)
    comeIntoView()
    await vi.advanceTimersByTimeAsync(500)

    await toggle(wrapper, '200 OK')
    await vi.advanceTimersByTimeAsync(2000)

    expect(wrapper.find('[data-testid="ping-status"]').text()).toContain('200 OK · 151ms · up')
    expect(wrapper.find('[data-testid="alert"]').attributes('aria-hidden')).toBe('true')
  })

  it('on a passing check, the log shows it, every day passes and no alert is out', async () => {
    const wrapper = mount(PingSimulator)

    await toggle(wrapper, '200 OK')

    expect(wrapper.find('[data-testid="ping-status"]').text()).toContain('200 OK · 151ms')
    expect(strip(wrapper).attributes('aria-label')).toBe('No outage in the last 90 days')
    const standby = wrapper.find('[data-testid="standby"]')
    expect(standby.attributes('aria-hidden')).toBe('false')
    expect(standby.text()).toContain('No alert fired · checking every 5 minutes')
    expect(wrapper.find('[data-testid="alert"]').attributes('aria-hidden')).toBe('true')
  })

  // The alert's facts mirror buildUptimeDownAlert's: the name, the reason, the URL.
  it("on a failing check, turns the log down, today's day red and sends the Telegram alert", async () => {
    const wrapper = mount(PingSimulator)

    await toggle(wrapper, 'HTTP 503')

    const status = wrapper.find('[data-testid="ping-status"]')
    expect(status.text()).toContain('HTTP 503, again at 14:32:30 · down')
    expect(strip(wrapper).attributes('aria-label')).toBe('1 of the last 90 days had an outage')
    expect(strip(wrapper).findAll('span')[89].attributes('aria-label')).toBe(
      'Today · down since 14:32',
    )
    const alert = wrapper.find('[data-testid="alert"]')
    expect(alert.attributes('aria-hidden')).toBe('false')
    expect(wrapper.find('[data-testid="standby"]').attributes('aria-hidden')).toBe('true')
    expect(alert.text()).toContain('acme-shop.com is down')
    expect(alert.text()).toContain('HTTP 503 · https://acme-shop.com')
    expect(alert.text()).toContain('via Telegram')
  })

  it('switches to the cron job story on its tab, opening on the missed ping', async () => {
    const wrapper = mount(PingSimulator)

    await toggle(wrapper, 'Cron job')

    expect(wrapper.attributes('aria-label')).toBe('Example: a cron job and its missed-ping alert')
    const status = wrapper.find('[data-testid="ping-status"]')
    expect(status.text()).toContain('03:05:00 no ping in the 5 min grace · down')
    expect(status.attributes('class')).toContain('var(--terminal-down)')
    expect(strip(wrapper).findAll('span')[89].attributes('aria-label')).toBe(
      'Tonight · no ping by 03:05',
    )
    const alert = wrapper.find('[data-testid="alert"]')
    expect(alert.attributes('aria-hidden')).toBe('false')
    expect(alert.text()).toContain('nightly-backup missed its ping')
    expect(alert.text()).toContain('Due at 03:00 UTC · no ping by the end of its 5 min grace')

    await toggle(wrapper, 'Ping OK')
    expect(status.text()).toContain('03:00:04 ping received · up')
    expect(wrapper.find('[data-testid="standby"]').text()).toContain(
      'No alert fired · standing by for 03:00 UTC',
    )
  })

  it('names every day of its strip, for the tooltip on hover', () => {
    const wrapper = mount(PingSimulator)

    const ticks = strip(wrapper).findAll('span')
    expect(ticks).toHaveLength(90)
    expect(ticks.every((t) => t.attributes('aria-label'))).toBe(true)
  })

  it('copies the crontab line, curl included, and keeps curl and its flags together', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    vi.stubGlobal('navigator', { ...navigator, clipboard: { writeText } })
    const wrapper = mount(PingSimulator)
    expect(wrapper.find('button[aria-label="Copy the crontab line"]').exists()).toBe(false)

    await toggle(wrapper, 'Cron job')
    const copy = wrapper.find('button[aria-label="Copy the crontab line"]')
    await copy.trigger('click')
    await flushPromises()

    expect(writeText).toHaveBeenCalledWith(
      '0 3 * * * /opt/backup.sh && curl -fsS checkmeup.net/ping/k7f2c9',
    )
    expect(copy.text()).toBe('Copied')
    const curl = wrapper.findAll('span').find((el) => el.text() === 'curl -fsS')!
    expect(curl.classes()).toContain('whitespace-nowrap')
  })

  // Both layers fill one grid cell, so the sandbox takes the taller one's
  // height at any width, whichever is showing.
  it('stacks the standby note and the alert in one cell, fading out the one not shown', async () => {
    const wrapper = mount(PingSimulator)
    const standby = () => wrapper.find('[data-testid="standby"]')
    const alert = () => wrapper.find('[data-testid="alert"]')

    await toggle(wrapper, '200 OK')
    for (const layer of [standby(), alert()])
      expect(layer.classes()).toEqual(expect.arrayContaining(['col-start-1', 'row-start-1']))
    expect(alert().classes()).toEqual(expect.arrayContaining(['opacity-0', 'pointer-events-none']))
    expect(standby().classes()).toContain('opacity-100')

    await toggle(wrapper, 'HTTP 503')
    expect(standby().classes()).toEqual(
      expect.arrayContaining(['opacity-0', 'pointer-events-none']),
    )
    expect(alert().classes()).toContain('opacity-100')
  })
})
