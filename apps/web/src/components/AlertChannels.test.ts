import { afterEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import AlertChannels from './AlertChannels.vue'

// The viewport the panels see: below lg they're tabs, from lg side by side.
function viewport(wide: boolean) {
  vi.stubGlobal('matchMedia', () => ({
    matches: wide,
    addEventListener: () => {},
    removeEventListener: () => {},
  }))
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('AlertChannels', () => {
  it('shows every channel under its name, three to a row, the webhook two columns wide', () => {
    const wrapper = mount(AlertChannels)

    expect(wrapper.findAll('h3').map((h) => h.text())).toEqual([
      'Telegram',
      'Slack',
      'Email',
      'SMS',
      'Signed webhook',
    ])
    expect(wrapper.find('.grid').classes()).toEqual(
      expect.arrayContaining(['grid-cols-1', 'lg:grid-cols-3']),
    )
    expect(wrapper.find('#channel-webhook').classes()).toContain('lg:col-span-2')
    expect(wrapper.text()).toContain('X-Checkmeup-Signature')
    expect(wrapper.text()).toContain('HMAC-SHA256 of the body')
  })

  // webhook.go sends the body with json.Marshal: one line, no spaces.
  it('shows the webhook body on one line, as it is sent', () => {
    const wrapper = mount(AlertChannels)

    expect(wrapper.find('[data-testid="webhook-body"]').text()).toBe(
      '{"eventType":"down","monitorName":"acme-shop.com","monitorType":"uptime","reason":"HTTP 503","timestamp":"2026-10-15T14:32:30Z"}',
    )
  })

  // Below lg a tab per channel, Telegram first; every panel stays in the
  // HTML, the others only hidden below lg, so from lg all show at once.
  it('drops the tabpanel role from lg, where no tabs are shown', async () => {
    viewport(true)
    const wrapper = mount(AlertChannels)
    await wrapper.vm.$nextTick()

    expect(wrapper.findAll('[role="tabpanel"]')).toHaveLength(0)
    expect(wrapper.find('#channel-slack').attributes('aria-labelledby')).toBeUndefined()
  })

  it('puts the channels behind tabs below lg, Telegram chosen first', async () => {
    viewport(false)
    const wrapper = mount(AlertChannels, { attachTo: document.body })
    const tabs = wrapper.findAll('[role="tab"]')
    const hiddenBelowLg = () =>
      wrapper
        .findAll('[role="tabpanel"]')
        .filter((p) => p.classes().includes('max-lg:hidden'))
        .map((p) => p.attributes('id'))

    expect(wrapper.find('[role="tablist"]').classes()).toContain('lg:hidden')
    expect(tabs.map((t) => t.text())).toEqual(['Telegram', 'Slack', 'Email', 'SMS', 'Webhook'])
    expect(tabs[0].attributes('aria-selected')).toBe('true')
    expect(hiddenBelowLg()).toEqual([
      'channel-slack',
      'channel-email',
      'channel-sms',
      'channel-webhook',
    ])

    await tabs[2].trigger('click')
    expect(tabs[2].attributes('aria-selected')).toBe('true')
    expect(hiddenBelowLg()).not.toContain('channel-email')
    expect(hiddenBelowLg()).toContain('channel-telegram')

    await tabs[2].trigger('keydown', { key: 'ArrowRight' })
    await wrapper.vm.$nextTick()
    expect(tabs[3].attributes('aria-selected')).toBe('true')
    expect(document.activeElement).toBe(tabs[3].element)
    await tabs[3].trigger('keydown', { key: 'ArrowRight' })
    await tabs[4].trigger('keydown', { key: 'ArrowRight' })
    expect(tabs[0].attributes('aria-selected')).toBe('true')
    wrapper.unmount()
  })

  it('shows the text an SMS channel gets, on paid plans only, a credit a send', () => {
    const wrapper = mount(AlertChannels)
    const sms = wrapper.find('[data-testid="sms"]')

    expect(sms.text()).toContain(
      'Checkmeup: acme-shop.com is DOWN (HTTP 503)',
    )
    expect(sms.text()).toContain('Paid plans')
    expect(sms.text()).toContain('One SMS credit per alert')
  })
})
