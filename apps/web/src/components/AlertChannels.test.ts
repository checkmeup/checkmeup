import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import AlertChannels from './AlertChannels.vue'

describe('AlertChannels', () => {
  it('shows every channel under its name, the webhook a band the grid\'s width', () => {
    const wrapper = mount(AlertChannels)

    expect(wrapper.findAll('h3').map((h) => h.text())).toEqual([
      'Telegram',
      'Slack',
      'Email',
      'SMS',
      'Signed Webhook',
    ])
    expect(wrapper.find('.grid').classes()).toEqual(
      expect.arrayContaining(['grid-cols-1', 'lg:grid-cols-2']),
    )
    expect(wrapper.find('#channel-webhook').classes()).toContain('lg:col-span-2')
    expect(wrapper.text()).toContain('X-Checkmeup-Signature')
  })

  // Below lg a tab per channel, Telegram first; every panel stays in the
  // HTML, the others only hidden below lg, so from lg all show at once.
  it('puts the channels behind tabs below lg, Telegram chosen first', async () => {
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

  it('shows the text an SMS channel gets, marked as on paid plans only', () => {
    const wrapper = mount(AlertChannels)
    const sms = wrapper.find('[data-testid="sms"]')

    expect(sms.text()).toContain(
      'Checkmeup: nightly-backup is DOWN (missed its ping - expected at 03:05:00 UTC, missed by 18s)',
    )
    expect(sms.text()).toContain('Paid plans')
  })
})
