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
    // The lead names what it monitors, and for whom.
    expect(wrapper.text()).toContain(
      'Uptime, cron job, SSL and domain monitoring for the sites you look after.',
    )
  })

  // The price under the field, and the cron job's way in on its own line,
  // not three things in one line of small print.
  it("puts the price under the hero's field and the cron job's link on its own line", () => {
    const wrapper = mountHome()

    expect(wrapper.find('#hero-url-note').text()).toBe('Free for 10 monitors, no card.')
    const links = wrapper.findAllComponents({ name: 'RouterLink' })
    const cron = links.find((c) => c.text() === 'Cron job? Get its ping URL →')!
    expect(cron.props('to')).toBe('/sign-up')
    expect(wrapper.find('form[data-test="hero-url-form"]').text()).not.toContain('Cron job')
    expect(links.some((c) => c.text().includes('read the docs'))).toBe(false)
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
    expect(facts.text()).toContain('About 23B events a day')
    // Each fact said once, in the story or the column.
    for (const fact of ['since 1991', '23B', "90 days' notice"]) {
      const card = wrapper.findAll('article').find((a) => a.text().includes("I'm Andrew"))!
      const text = card.text().replace(/\s+/g, ' ')
      expect(text.split(fact).length - 1, fact).toBe(1)
    }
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

    // The page ends on the promise it opens with.
    expect(wrapper.findComponent({ name: 'CtaBanner' }).text()).toContain(
      'Know before your client does.',
    )
    // Its subtitle asks for a URL, so it holds the hero's URL field again,
    // under its own id.
    const banner = wrapper.findComponent({ name: 'CtaBanner' })
    expect(banner.find('[data-test="cta-url-form"]').exists()).toBe(true)
    expect(banner.find('#cta-url').exists()).toBe(true)
    expect(wrapper.findAll('#hero-url')).toHaveLength(1)
  })

  // One story from the headline down: a client's site goes down, and the
  // hero's sandbox shows it first, the cron job a tab away.
  it("opens the hero's sandbox on a website going down, the cron job on its own tab", async () => {
    const wrapper = mountHome()
    await flushPromises()

    const example = wrapper.find('[aria-label="Example: a website and its downtime alert"]')
    await example
      .findAll('button')
      .find((b) => b.text() === 'HTTP 503')!
      .trigger('click')
    expect(example.text()).toContain('acme-shop.com is down')
    expect(example.text()).not.toContain('curl -fsS')

    await example
      .findAll('button')
      .find((b) => b.text() === 'Cron job')!
      .trigger('click')
    expect(wrapper.text().split('curl -fsS checkmeup.net/ping/')).toHaveLength(2)
    expect(example.text()).toContain('nightly-backup missed its ping')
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

  it('wraps the badge snippet only after a slash or a space, never mid-word or in a scrollbar', () => {
    const wrapper = mountHome()

    const snippet = wrapper.findAll('code').find((c) => c.text().includes('badge.svg'))!
    expect(snippet.text()).toBe(
      '[![status](https://checkmeup.net/status/checkmeup-net/badge.svg)](https://checkmeup.net/status/checkmeup-net)',
    )
    expect(snippet.classes()).not.toContain('break-all')
    expect(snippet.classes()).not.toContain('overflow-x-auto')
    expect(snippet.html()).toContain('checkmeup.net/</span><wbr>')
    expect(snippet.html()).not.toContain('https:/</span><wbr>')
    expect(snippet.html()).not.toMatch(/badge\.sv<\/span><wbr>/)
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

  it("shows the sandbox's outage as Telegram, a signed webhook, Slack, email and SMS send it", () => {
    const wrapper = mountHome()
    const channel = (name: string) =>
      wrapper
        .findAll('h3')
        .find((h) => h.text() === name)!
        .element.closest('[role="tabpanel"]')!.textContent

    expect(wrapper.text()).toContain("What you get when a client's site goes down.")
    expect(channel('Telegram')).toContain('acme-shop.com is down')
    expect(channel('Telegram')).toContain('https://acme-shop.com')
    expect(channel('Slack')).toContain('🔴 acme-shop.com is down')
    expect(channel('Slack')).toContain('uptime')
    expect(channel('Email')).toContain('DOWN: acme-shop.com')
    expect(channel('Email')).toContain('Reason: HTTP 503')
    expect(channel('SMS')).toContain('Checkmeup: acme-shop.com is DOWN (HTTP 503)')

    const webhook = channel('Signed webhook')
    expect(webhook).toContain('POST /hooks/checkmeup HTTP/1.1')
    expect(webhook).toContain('X-Checkmeup-Signature: 7c1e9a…f03b')
    expect(webhook).toContain('"eventType":"down",')
    expect(webhook).toContain('"monitorType":"uptime",')
    expect(webhook).toContain('"timestamp":"2026-10-15T14:32:30Z"}')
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

  // ~1 check a minute for all of Checkmeup read as no one using it.
  it("puts checkmeup.net's live strip on the founder's card, without a small checks counter", async () => {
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

    expect(wrapper.text()).not.toContain('28,396')
    const card = wrapper.find('[aria-label="Key facts"]').element.closest('article')!
    expect(card.textContent).toContain('one Go service, PostgreSQL and one server.')
    expect(card.textContent).toContain('days ago')
  })
})
