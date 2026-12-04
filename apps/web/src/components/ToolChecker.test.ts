import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import ToolChecker from './ToolChecker.vue'

// Renders a route object as its URL, so a test can read the hand-off query.
const RouterLinkStub = {
  name: 'RouterLink',
  props: ['to'],
  computed: {
    href(this: { to: string | { path: string; query: Record<string, string> } }) {
      return typeof this.to === 'string'
        ? this.to
        : `${this.to.path}?${new URLSearchParams(this.to.query)}`
    },
  },
  template: '<a :href="href"><slot /></a>',
}

function mountChecker(tool = 'domain') {
  return mount(ToolChecker, {
    props: {
      tool,
      endpoint: `/api/v1/tools/${tool}`,
      param: 'domain',
      inputLabel: 'Domain',
      placeholder: 'example.com',
      detailKey: 'registrar',
      detailLabel: 'Registrar',
      monitorCta: 'Get an alert before this domain expires.',
    },
    global: { stubs: { RouterLink: RouterLinkStub } },
  })
}

async function checkDomain(body: unknown, status = 200, tool = 'domain', input = 'example.com') {
  vi.stubGlobal(
    'fetch',
    vi.fn(() => Promise.resolve({ ok: status < 400, status, json: () => Promise.resolve(body) })),
  )
  const wrapper = mountChecker(tool)
  await wrapper.find('input').setValue(input)
  await wrapper.find('form').trigger('submit')
  await flushPromises()
  return wrapper
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('ToolChecker', () => {
  it('shows the expiry, days left and registrar, with an offer to monitor it', async () => {
    const wrapper = await checkDomain({
      domain: 'example.com',
      expiresAt: '2027-06-01T00:00:00Z',
      daysLeft: 12,
      registrar: 'Example Registrar',
    })

    expect(wrapper.text()).toContain('Expires in 12 days')
    expect(wrapper.text()).toContain('June 1, 2027')
    expect(wrapper.text()).toContain('Example Registrar')
    expect(wrapper.text()).toContain('Get an alert before this domain expires.')
    expect(wrapper.find('a[href^="/sign-up"]').text()).toContain('Monitor it free')
  })

  it('counts a click on "Monitor it free" with the checker it came from', async () => {
    const sendBeacon = vi.fn(() => true)
    vi.stubGlobal('navigator', { ...navigator, sendBeacon })
    const wrapper = await checkDomain({
      domain: 'example.com',
      expiresAt: '2027-06-01T00:00:00Z',
      daysLeft: 200,
      registrar: 'Example Registrar',
    })

    await wrapper.find('a[href^="/sign-up"]').trigger('click')

    expect(sendBeacon).toHaveBeenCalledWith('/api/v1/hit?step=checker-sign-up&tool=domain')
  })

  it('hands the domain just checked on to sign-up', async () => {
    const wrapper = await checkDomain({
      domain: 'example.com',
      expiresAt: '2027-06-01T00:00:00Z',
      daysLeft: 200,
      registrar: 'Example Registrar',
    })

    expect(wrapper.find('a[href^="/sign-up"]').attributes('href')).toBe(
      '/sign-up?monitor=domain&target=example.com',
    )
  })

  it('hands on the host as the API read it, not the URL typed', async () => {
    const wrapper = await checkDomain(
      {
        host: 'www.example.com',
        expiresAt: '2027-06-01T00:00:00Z',
        daysLeft: 80,
        issuer: "Let's Encrypt",
      },
      200,
      'ssl',
      'https://WWW.example.com/pricing',
    )

    expect(wrapper.find('a[href^="/sign-up"]').attributes('href')).toBe(
      '/sign-up?monitor=ssl&target=www.example.com',
    )
  })

  it("shows a domain's lifecycle stage when the registry lists one", async () => {
    for (const [stage, label] of [
      ['active', 'Active'],
      ['grace', 'Grace period'],
      ['redemption', 'Redemption'],
      ['pending_delete', 'Pending delete'],
    ]) {
      const wrapper = await checkDomain({
        domain: 'example.com',
        expiresAt: '2026-10-01T00:00:00Z',
        daysLeft: -40,
        registrar: 'Example Registrar',
        stage,
      })
      const row = wrapper.findAll('dt').find((dt) => dt.text() === 'Stage')
      expect(row?.element.nextElementSibling?.textContent).toBe(label)
      wrapper.unmount()
    }
  })

  it('shows no stage when the registry lists none', async () => {
    const wrapper = await checkDomain({
      domain: 'example.com',
      expiresAt: '2027-06-01T00:00:00Z',
      daysLeft: 200,
      registrar: 'Example Registrar',
    })

    expect(wrapper.findAll('dt').map((dt) => dt.text())).not.toContain('Stage')
  })

  it('shows why a check failed instead of a result', async () => {
    const wrapper = await checkDomain(
      { error: 'domain not found in registry (whois)', code: 'check_failed' },
      422,
    )

    expect(wrapper.find('[role="alert"]').text()).toBe('domain not found in registry (whois)')
    expect(wrapper.find('a[href^="/sign-up"]').exists()).toBe(false)
  })
})
