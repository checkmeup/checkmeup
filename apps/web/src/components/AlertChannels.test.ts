import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import AlertChannels from './AlertChannels.vue'

describe('AlertChannels', () => {
  it('shows every channel at once, each under its name, none behind a tab', () => {
    const wrapper = mount(AlertChannels)

    expect(wrapper.find('[role="tablist"]').exists()).toBe(false)
    expect(wrapper.findAll('h3').map((h) => h.text())).toEqual([
      'Telegram',
      'Slack',
      'Email',
      'SMS',
      'Signed Webhook',
    ])
    expect(wrapper.text()).toContain('X-Checkmeup-Signature')
  })

  // Three columns: Telegram over Slack, Email over SMS, then the webhook the
  // full height of the row, so no column ends short of the others.
  it('lays the channels out in three columns, the webhook alone in the last', () => {
    const wrapper = mount(AlertChannels)

    expect(wrapper.classes()).toEqual(
      expect.arrayContaining(['grid', 'grid-cols-1', 'lg:grid-cols-3', 'gap-5', 'items-stretch']),
    )
    const columns = wrapper.findAll(':scope > div').map((c) => c.findAll('h3').map((h) => h.text()))
    expect(columns).toEqual([['Telegram', 'Slack'], ['Email', 'SMS'], ['Signed Webhook']])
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
