import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { QueryClient, VueQueryPlugin } from '@tanstack/vue-query'
import HomeView from './HomeView.vue'

vi.mock('@/layouts/LandingLayout.vue', () => ({
  default: { name: 'LandingLayout', template: '<div><slot /></div>' },
}))

const RouterLinkStub = {
  name: 'RouterLink',
  props: ['to'],
  template: '<a><slot /></a>',
}

function mountHome(options: { attachTo?: Element } = {}) {
  return mount(HomeView, {
    ...options,
    global: {
      stubs: { RouterLink: RouterLinkStub },
      plugins: [
        [
          VueQueryPlugin,
          { queryClient: new QueryClient({ defaultOptions: { queries: { retry: false } } }) },
        ],
      ],
    },
  })
}

describe('HomeView', () => {
  // The hero asks for checkmeup.net's live status on mount; with no server
  // here it shows the example strip.
  beforeEach(() => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: false }))
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('mounts without throwing', () => {
    expect(() => mountHome()).not.toThrow()
  })

  it('renders the hero heading and subheading', () => {
    const wrapper = mountHome()

    expect(wrapper.find('h1').text()).toBe('Know before your client does.')
    expect(wrapper.text()).toContain('Add one line to the end of a cron job')
  })

  it('renders the hero CTA links', () => {
    const wrapper = mountHome()

    const links = wrapper.findAllComponents({ name: 'RouterLink' })
    const signUp = links.find((c) => c.text().includes('or monitor a cron job'))
    const docs = links.find((c) => c.text().includes('read the docs'))

    expect(signUp).toBeTruthy()
    expect(signUp!.props('to')).toBe('/sign-up')
    expect(docs).toBeTruthy()
    expect(docs!.props('to')).toBe('/docs')
  })

  it('shows each of the six monitor types as a card with how often it looks, two lines on it, and a preview', () => {
    const wrapper = mountHome()

    const card = (id: string) => wrapper.find(`article#${id}`).text()
    expect(card('cron')).toContain('Cron job monitoring')
    expect(card('cron')).toContain('0 3 * * *')
    expect(card('cron')).toContain('a run never finishes')
    expect(card('cron')).not.toContain('Watches')
    expect(card('cron')).not.toContain('Alerts you when')
    expect(card('uptime')).toContain('Uptime monitoring')
    expect(card('uptime')).toContain('142ms')
    expect(card('uptime')).toContain('200 OK')
    expect(card('ssl')).toContain('SSL expiry monitoring')
    expect(card('ssl')).toContain('14 days left')
    expect(card('domain')).toContain('Domain expiry monitoring')
    expect(card('domain')).toContain('Expires in 30d')
    expect(card('port')).toContain('Port (TCP) monitoring')
    expect(card('port')).toContain('tcp://db.internal:5432')
    expect(card('port')).toContain('OPEN (4ms)')
    expect(card('port')).toContain('Connects to host:port')
    expect(card('dns')).toContain('DNS record monitoring')
    expect(card('dns')).toContain('203.0.113.10')
    expect(card('dns')).toContain('198.51.100.7')
    expect(card('dns')).toContain('Alerts if it changes or stops resolving')
    expect(wrapper.find('table#monitor-types').exists()).toBe(false)

    // How often, in the card's corner: mono for a value, not for a phrase.
    const often = (id: string) => wrapper.find(`article#${id} [data-testid="often"]`)
    expect(often('cron').text()).toBe('Schedule + grace')
    expect(often('cron').classes()).not.toContain('font-mono')
    expect(often('uptime').text()).toBe('1 min')
    expect(often('uptime').classes()).toContain('font-mono')
    expect(often('ssl').text()).toBe('daily')
  })

  it("draws the domain card's sent warning amber, as a warning, not red as an outage", () => {
    const wrapper = mountHome()

    const sent = wrapper.findAll('article#domain span').find((s) => s.text() === '30d sent')!
    expect(sent.classes().join(' ')).toContain('text-[var(--status-degraded)]')
    expect(sent.classes().join(' ')).not.toContain('status-down')
  })

  it('links the three free tools from a note under the monitor cards', () => {
    const wrapper = mountHome()

    const note = wrapper.find('[data-testid="free-tools"]').text().replace(/\s+/g, ' ')
    expect(note).toBe(
      'Test a client domain right now, no signup required: SSL certificate checker · Domain expiry checker · DNS lookup.',
    )

    const targets = wrapper.findAllComponents({ name: 'RouterLink' }).map((c) => c.props('to'))
    expect(targets).toEqual(
      expect.arrayContaining([
        '/tools/ssl-checker',
        '/tools/domain-expiry-checker',
        '/tools/dns-lookup',
      ]),
    )
  })

  it('renders the status pages highlight section', () => {
    const wrapper = mountHome()

    expect(wrapper.text()).toContain('Give your clients a page they can bookmark.')

    const links = wrapper.findAllComponents({ name: 'RouterLink' })
    const cta = links.find((c) => c.text().includes('Create a status page'))
    expect(cta).toBeTruthy()
    expect(cta!.props('to')).toBe('/sign-up')
  })

  it('gives each plan row a full-width label for phones and a row header for wider screens', () => {
    const wrapper = mountHome()

    const phoneLabels = wrapper.findAll('td[colspan="5"]').map((td) => td.text())
    expect(phoneLabels).toContain('Monitors')
    expect(phoneLabels).toContain('SMS credits / month')
    const rowHeaders = wrapper.findAll('th[scope="row"]').map((th) => th.text())
    expect(rowHeaders).toContain('Monitors')
  })

  it('renders all four pricing plans with correct prices', () => {
    const wrapper = mountHome()

    expect(wrapper.text()).toContain('Hobby')
    expect(wrapper.text()).toContain('Free')
    expect(wrapper.text()).toContain('Solo')
    expect(wrapper.text()).toContain('$9')
    expect(wrapper.text()).toContain('Startup')
    expect(wrapper.text()).toContain('$29')
    expect(wrapper.text()).toContain('Enterprise')
    expect(wrapper.text()).toContain('$99')
  })

  it('compares plans by only what differs, and says once what every plan gets', () => {
    const wrapper = mountHome()

    expect(wrapper.text()).toContain('White-label status pages')
    expect(wrapper.text()).toContain('SMS credits / month')
    expect(wrapper.text()).toContain('Every plan: all six monitor types')
    expect(wrapper.text()).not.toContain('Telegram, Slack & email alerts')
  })

  // No plan has paying users to back a "Most popular" claim yet.
  it('claims no plan is the most popular', () => {
    const wrapper = mountHome()

    expect(wrapper.text()).not.toContain('Most popular')
  })

  it('names the engineer who runs it and links to the About page', () => {
    const wrapper = mountHome()

    expect(wrapper.text()).toContain("I'm Andrew Molyuk.")
    expect(wrapper.text()).toContain("90 days' notice")
    expect(wrapper.find('img[src="/img/andrew.jpg"]').exists()).toBe(true)
    const links = wrapper.findAllComponents({ name: 'RouterLink' })
    expect(links.find((c) => c.text().includes('More about me'))!.props('to')).toBe('/about')
    // Its key facts and links in a column beside the story.
    const facts = wrapper.find('article aside[aria-label="Key facts"]')
    expect(facts.text()).toContain('since 1991')
    expect(facts.text()).toContain('More about me')
    expect(facts.text()).toContain('Source on GitHub')
  })

  it('renders the full pricing details link', () => {
    const wrapper = mountHome()

    const links = wrapper.findAllComponents({ name: 'RouterLink' })
    const pricingLink = links.find((c) => c.text().includes('See full pricing details'))
    expect(pricingLink).toBeTruthy()
    expect(pricingLink!.props('to')).toBe('/pricing')
  })

  it('renders the closing CTA banner', () => {
    const wrapper = mountHome()

    expect(wrapper.text()).toContain("Find out whether tonight's backup ran.")
    // One wording for signing up: "Start free" here and in the header, the
    // hero's adding "no credit card".
    const cta = wrapper
      .findComponent({ name: 'CtaBanner' })
      .findAllComponents({ name: 'RouterLink' })
      .find((c) => c.text() === 'Start free')!
    expect(cta.props('to')).toBe('/sign-up')
  })

  it("shows the cron line once, in the hero's terminal, and the alert it produces once the run misses", async () => {
    const wrapper = mountHome()

    expect(wrapper.text().split('curl -fsS checkmeup.net/ping/')).toHaveLength(2)
    // The hero's replay unpresses the toggle on mount; radix sees it a tick later.
    await flushPromises()
    const example = wrapper.find('[aria-label="Example: a cron job and its missed-ping alert"]')
    await example
      .findAll('button')
      .find((b) => b.text().includes('Missed +18s'))!
      .trigger('click')
    expect(example.text()).toContain('curl -fsS checkmeup.net/ping/')
    expect(example.text()).toContain('nightly-backup missed its ping')
    expect(example.text()).toContain('03:00 + 5 min grace, no ping')
  })

  it("ends the example strip on tonight's miss, matching the alert above it", async () => {
    const wrapper = mountHome()
    await flushPromises()

    const strip = wrapper.find('[aria-label="1 of the last 90 checks failed"]')
    const ticks = strip.findAll('span')
    expect(ticks[89].attributes('style')).toContain('var(--status-down)')
    expect(ticks[88].attributes('style')).not.toContain('var(--status-down)')
    expect(wrapper.text()).toContain('Down')
  })

  it('renders the status page live mockup', () => {
    const wrapper = mountHome()

    expect(wrapper.text()).toContain('All systems operational')
    expect(wrapper.text()).toContain('acme-shop.com')
    expect(wrapper.text()).toContain('Operational')
    expect(wrapper.text()).not.toContain('Hourly Cron Monitor')
    // Each row's uptime, and a red day only on the row whose uptime fell short.
    expect(wrapper.findAll('[data-testid="mockup-uptime"]').map((u) => u.text())).toEqual([
      '99.98%',
      '99.86%',
      '100%',
    ])
    expect(wrapper.find('[aria-label="1 of the last 40 checks failed"]').exists()).toBe(true)
  })

  it('keeps the badge snippet on one line that scrolls, rather than breaking a word', () => {
    const wrapper = mountHome()

    const snippet = wrapper.findAll('code').find((c) => c.text().includes('badge.svg'))!
    expect(snippet.classes()).toEqual(expect.arrayContaining(['whitespace-nowrap', 'overflow-x-auto']))
    expect(snippet.classes()).not.toContain('break-all')
  })

  it('marks an included feature in the plan comparison with an icon labelled Included', () => {
    const wrapper = mountHome()

    // White-label status pages: not on Hobby, included on the three paid plans.
    expect(wrapper.findAll('table [aria-label="Included"]')).toHaveLength(3)
    expect(wrapper.find('table').text()).not.toContain('✓')
  })

  it('has no testimonials', () => {
    const wrapper = mountHome()

    expect(wrapper.find('blockquote').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('Loved by')
  })

  it('links each monitor type in the hero eyebrow to its row, without a hash in the URL', async () => {
    const wrapper = mountHome({ attachTo: document.body })

    for (const id of ['cron', 'uptime', 'ssl', 'domain', 'port', 'dns']) {
      const row = wrapper.find(`article#${id}`)
      expect(row.exists()).toBe(true)
      const scrollIntoView = vi.fn()
      row.element.scrollIntoView = scrollIntoView

      const link = wrapper.findAll('a').find((a) => a.text() === id)!
      expect(link.attributes('href')).toBe(`#${id}`)
      await link.trigger('click')
      expect(scrollIntoView).toHaveBeenCalledWith({ behavior: 'smooth' })
    }
    expect(window.location.hash).toBe('')
    wrapper.unmount()
  })

  it('shows the same missed ping as Telegram, a signed webhook, Slack, email and SMS send it', () => {
    const wrapper = mountHome()
    const channel = (name: string) =>
      wrapper
        .findAll('h3')
        .find((h) => h.text() === name)!
        .element.closest('[role="tabpanel"]')!.textContent

    expect(wrapper.text()).toContain('The same miss, as it reaches each channel.')
    expect(channel('Telegram')).toContain('nightly-backup missed its ping')
    expect(channel('Telegram')).toContain('0 3 * * *')
    expect(channel('Slack')).toContain('🔴 nightly-backup is down')
    expect(channel('Slack')).toContain('missed its ping — expected at 03:05:00 UTC, missed by 18s')
    expect(channel('Email')).toContain('DOWN: nightly-backup missed its ping')
    expect(channel('Email')).toContain('Expected at: 03:05:00 UTC')
    expect(channel('SMS')).toContain('Checkmeup: nightly-backup is DOWN (missed its ping')

    const webhook = channel('Signed Webhook')
    expect(webhook).toContain('POST /hooks/checkmeup HTTP/1.1')
    expect(webhook).toContain('X-Checkmeup-Signature: 7c1e9a…f03b')
    expect(webhook).toContain('"eventType": "down",')
    expect(webhook).toContain('"timestamp": "2026-10-15T03:05:18Z"\n}')
  })

  it('copies the badge snippet in the chosen format', async () => {
    const writeText = vi.fn()
    vi.stubGlobal('navigator', { ...navigator, clipboard: { writeText } })
    const wrapper = mountHome()

    const copy = wrapper.find('button[aria-label="Copy the badge snippet"]')
    await copy.trigger('click')
    expect(writeText).toHaveBeenLastCalledWith(
      '[![status](https://checkmeup.net/status/checkmeup-net/badge.svg)](https://checkmeup.net/status/checkmeup-net)',
    )
    expect(copy.text()).toBe('Copied!')

    await wrapper
      .findAll('button')
      .find((b) => b.text() === 'HTML')!
      .trigger('click')
    await copy.trigger('click')
    expect(writeText).toHaveBeenLastCalledWith(
      '<a href="https://checkmeup.net/status/checkmeup-net"><img src="https://checkmeup.net/status/checkmeup-net/badge.svg" alt="status"></a>',
    )
  })

  it('highlights the smallest plan that fits the monitors picked on the slider', async () => {
    const wrapper = mountHome({ attachTo: document.body })
    // The slider renders once mounted (PlanSlider.vue).
    await flushPromises()
    const fitting = () => wrapper.find('th[data-fits]').text()
    const thumb = wrapper.find('[role="slider"]')

    expect(thumb.attributes('aria-valuetext')).toBe('30 monitors')
    expect(fitting()).toContain('Solo')

    await thumb.trigger('keydown', { key: 'End' })
    expect(thumb.attributes('aria-valuetext')).toBe('1000 monitors')
    expect(fitting()).toContain('Enterprise')

    await thumb.trigger('keydown', { key: 'Home' })
    expect(thumb.attributes('aria-valuetext')).toBe('10 monitors')
    expect(fitting()).toContain('Hobby')
    wrapper.unmount()
  })

  it("counts on the founder's card the checks Checkmeup ran in the last 30 days, once there are enough", async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn((url: string) =>
        Promise.resolve(
          url === '/api/v1/stats'
            ? {
                ok: true,
                json: async () => ({ monitors: 9, pings30d: 0, checks30d: 28396, incidents30d: 7 }),
              }
            : { ok: false },
        ),
      ),
    )
    const wrapper = mountHome()
    await flushPromises()

    expect(wrapper.find('[data-testid="founder-checks"]').text()).toBe(
      '28,396 checks in the last 30 days',
    )
    expect(wrapper.text()).toContain(
      'one Go service, PostgreSQL and one server, with every check it runs counted on this page.',
    )
  })

  it("leaves the founder's counter out while the checks are too few to show", async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn((url: string) =>
        Promise.resolve(
          url === '/api/v1/stats'
            ? {
                ok: true,
                json: async () => ({ monitors: 9, pings30d: 0, checks30d: 900, incidents30d: 0 }),
              }
            : { ok: false },
        ),
      ),
    )
    const wrapper = mountHome()
    await flushPromises()

    expect(wrapper.find('[data-testid="founder-checks"]').exists()).toBe(false)
    // The sentence promises the counter, so it goes with it.
    expect(wrapper.text()).toContain('one Go service, PostgreSQL and one server.')
    expect(wrapper.text()).not.toContain('counted on this page')
  })

  it('asks for the platform totals once, though the hero and the founder card both show them', async () => {
    const fetchMock = vi.fn((url: string) =>
      Promise.resolve(
        url === '/api/v1/stats'
          ? {
              ok: true,
              json: async () => ({ monitors: 9, pings30d: 0, checks30d: 28396, incidents30d: 7 }),
            }
          : { ok: false },
      ),
    )
    vi.stubGlobal('fetch', fetchMock)
    const wrapper = mountHome()
    await flushPromises()

    expect(fetchMock.mock.calls.filter(([url]) => url === '/api/v1/stats')).toHaveLength(1)
    expect(wrapper.text()).toContain('28,396 checks across Checkmeup in the last 30 days')
    expect(wrapper.find('[data-testid="founder-checks"]').text()).toBe(
      '28,396 checks in the last 30 days',
    )
  })
})
