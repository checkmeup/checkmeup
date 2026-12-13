import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import AboutView from './AboutView.vue'

vi.mock('vue-router', () => ({
  RouterLink: { name: 'RouterLink', props: ['to'], template: '<a><slot /></a>' },
}))

vi.mock('@/layouts/LandingLayout.vue', () => ({
  default: { name: 'LandingLayout', template: '<div><slot /></div>' },
}))

// The live strip fetches checkmeup.net's status and platform stats; it has
// tests of its own.
vi.mock('@/components/OwnStatusStrip.vue', () => ({
  default: { name: 'OwnStatusStrip', props: ['exampleOnFailure'], template: '<div />' },
}))

describe('AboutView', () => {
  it('mounts without throwing', () => {
    expect(() => mount(AboutView)).not.toThrow()
  })

  it('renders the hero heading, naming who it is for', () => {
    const wrapper = mount(AboutView)

    expect(wrapper.find('h1').text()).toBe(
      "Built by one developer, for people who look after other people's sites.",
    )
  })

  it('speaks as one person, not a team', () => {
    const text = mount(AboutView).text()

    expect(text).not.toMatch(/\b(we|We|we'd|We'd|our|Our)\b/)
    expect(text).toContain("Things I won't do")
  })

  it('renders the founder name, record and labelled links', () => {
    const wrapper = mount(AboutView)

    expect(wrapper.find('h2#founder').text()).toBe('Andrew Molyuk')
    expect(wrapper.text()).toContain('writing software since 1991')
    expect(wrapper.text()).toContain('23B events a day')
    const github = wrapper.find('a[href="https://github.com/andrewmolyuk"]')
    expect(github.text()).toBe('GitHub')
  })

  it("shows Checkmeup's own live status, without an example on failure", () => {
    const strip = mount(AboutView).findComponent({ name: 'OwnStatusStrip' })

    expect(strip.exists()).toBe(true)
    expect(strip.props('exampleOnFailure')).toBe(false)
  })

  it('renders the stack list', () => {
    const wrapper = mount(AboutView)

    expect(wrapper.text()).toContain('Go · Chi · sqlc · goose')
    expect(wrapper.text()).toContain('PostgreSQL')
  })

  it('renders the license note and the changelog link', () => {
    const wrapper = mount(AboutView)

    expect(wrapper.text()).toContain('Business Source License')
    const licenseLink = wrapper.find(
      'a[href="https://github.com/checkmeup/checkmeup/blob/main/LICENSE.md"]',
    )
    expect(licenseLink.exists()).toBe(true)
    const changelog = wrapper
      .findAllComponents({ name: 'RouterLink' })
      .find((c) => c.text() === 'changelog')
    expect(changelog!.props('to')).toBe('/changelog')
  })

  it('leads every promise with its negation, the shutdown one last', () => {
    const leads = mount(AboutView)
      .findAll('li strong')
      .map((s) => s.text())

    expect(leads.length).toBe(5)
    for (const lead of leads) expect(lead).toMatch(/^No /)
    expect(leads.at(-1)).toBe('No shutdown without warning.')
  })

  it('renders the final CTA linking to sign-up', () => {
    const wrapper = mount(AboutView)

    const cta = wrapper
      .findAllComponents({ name: 'RouterLink' })
      .find((c) => c.text().includes('Start free'))
    expect(cta).toBeTruthy()
    expect(cta!.props('to')).toBe('/sign-up')
  })

  it('renders contact links', () => {
    const wrapper = mount(AboutView)

    const mailLink = wrapper.find('a[href="mailto:andrew@checkmeup.net"]')
    expect(mailLink.exists()).toBe(true)

    const issueLink = wrapper.find('a[href="https://github.com/checkmeup/checkmeup/issues"]')
    expect(issueLink.exists()).toBe(true)
  })
})
