import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import DocsView from './DocsView.vue'

vi.mock('@/layouts/LandingLayout.vue', () => ({
  default: { name: 'LandingLayout', template: '<div><slot /></div>' },
}))

vi.mock('vue-router', () => ({
  RouterLink: { template: '<a><slot /></a>' },
}))

describe('DocsView', () => {
  it('mounts without throwing', () => {
    expect(() => mount(DocsView)).not.toThrow()
  })

  it('renders the hero heading', () => {
    const wrapper = mount(DocsView)

    expect(wrapper.text()).toContain('Documentation')
  })

  it('renders a sidebar nav link for every documented section', () => {
    const wrapper = mount(DocsView)

    const navLinks = wrapper.findAll('nav a')
    const hrefs = navLinks.map((a) => a.attributes('href'))

    expect(hrefs).toEqual([
      '#getting-started',
      '#cron',
      '#uptime',
      '#ssl',
      '#domain',
      '#port',
      '#dns',
      '#projects',
      '#telegram',
      '#email',
      '#webhook',
      '#slack',
      '#sms',
      '#status-pages',
      '#incidents',
      '#maintenance',
      '#appearance',
      '#plans',
      '#api',
      '#mcp',
      '#help',
    ])
  })

  it('renders all key section headings', () => {
    const wrapper = mount(DocsView)

    expect(wrapper.text()).toContain('Getting started')
    expect(wrapper.text()).toContain('Cron job monitoring')
    expect(wrapper.text()).toContain('Uptime monitoring')
    expect(wrapper.text()).toContain('SSL expiry monitoring')
    expect(wrapper.text()).toContain('Domain expiry monitoring')
    expect(wrapper.text()).toContain('Port (TCP) monitoring')
    expect(wrapper.find('#projects h2').text()).toBe('Projects')
    expect(wrapper.text()).toContain('Telegram alerts')
    expect(wrapper.text()).toContain('Email alerts')
    expect(wrapper.text()).toContain('Slack alerts')
    expect(wrapper.text()).toContain('Status pages')
    expect(wrapper.text()).toContain('Incident management')
    expect(wrapper.text()).toContain('Maintenance windows')
    expect(wrapper.text()).toContain('Appearance')
    expect(wrapper.text()).toContain('Plans & limits')
    expect(wrapper.text()).toContain('Public API')
    expect(wrapper.text()).toContain('Need help?')
  })

  it('documents the cron ping URL usage', () => {
    const wrapper = mount(DocsView)

    expect(wrapper.text()).toContain(
      'your-job.sh && curl -fsS -m 10 --retry 3 https://checkmeup.net/ping/<your-monitor-token>',
    )
    expect(wrapper.text()).not.toContain('curl -s ')
  })

  it('documents the public API status endpoint with a curl example', () => {
    const wrapper = mount(DocsView)

    expect(wrapper.text()).toContain('X-API-Key: cmu_live_...')
    expect(wrapper.text()).toContain(
      'https://checkmeup.net/api/v1/public/monitors/cron/<monitor-id>/status',
    )
    expect(wrapper.text()).toContain('lastPingMetadata')
  })

  it('documents the MCP server with Claude Code and Cursor config snippets using X-API-Key', () => {
    const text = mount(DocsView).find('#mcp').text()

    expect(text).toContain('MCP server')
    expect(text).toContain('https://checkmeup.net/api/v1/mcp')
    expect(text).toContain(
      'claude mcp add --transport http checkmeup https://checkmeup.net/api/v1/mcp --header "X-API-Key: cmu_live_..."',
    )
    expect(text).toContain('"url": "https://checkmeup.net/api/v1/mcp"')
    expect(text).toContain('"headers": { "X-API-Key": "cmu_live_..." }')
    for (const tool of [
      'list_monitors',
      'get_monitor',
      'create_cron_monitor',
      'create_uptime_monitor',
      'create_ssl_monitor',
      'create_domain_monitor',
    ]) {
      expect(text).toContain(tool)
    }
    expect(text).toContain('read-write')
  })

  it('no longer says API keys are read-only for now', () => {
    expect(mount(DocsView).text()).not.toContain('Keys are read-only for now')
  })

  it('documents projects: grouping, the alert prefix and webhook fields', () => {
    const text = mount(DocsView).find('#projects').text()
    expect(text).toContain('[Acme] nightly-backup missed its ping')
    expect(text).toContain('projectId')
    expect(text).toContain('/monitors?project=')
  })

  it('renders the plans and limits table with all four tiers', () => {
    const wrapper = mount(DocsView)

    expect(wrapper.text()).toContain('Hobby — Free')
    expect(wrapper.text()).toContain('Solo — $9/mo')
    expect(wrapper.text()).toContain('Startup — $29/mo')
    expect(wrapper.text()).toContain('Enterprise — $99/mo')
  })

  it('routes help to in-app feedback, email, and GitHub Issues rather than a feature board', () => {
    const wrapper = mount(DocsView)

    expect(wrapper.text()).toContain('Suggest a feature')
    expect(wrapper.text()).toContain('andrew@checkmeup.net')
    expect(wrapper.text()).toContain('Open an issue')

    const githubLink = wrapper
      .findAll('a')
      .find((a) => a.attributes('href') === 'https://github.com/checkmeup/checkmeup/issues')
    expect(githubLink).toBeTruthy()

    const mailLink = wrapper
      .findAll('a')
      .find((a) => a.attributes('href') === 'mailto:andrew@checkmeup.net')
    expect(mailLink).toBeTruthy()
  })
})
