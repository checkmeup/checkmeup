import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import LandingLayout from './LandingLayout.vue'
import { useTheme } from '@/lib/theme'

const Page = { template: '<p>page</p>' }

// A layout left mounted keeps the page light (lib/theme.ts counts them).
enableAutoUnmount(afterEach)

// A real router, with /blog/:slug a sibling of /blog as in src/router/routes.ts:
// RouterLink's own active-class only covers nested routes, which is the case
// these tests pin.
async function mountAt(path: string) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      '/',
      '/docs',
      '/faq',
      '/pricing',
      '/blog',
      '/blog/:slug',
      '/about',
      '/sign-in',
      '/sign-up',
    ].map((p) => ({ path: p, component: Page })),
  })
  await router.push(path)
  await router.isReady()
  return mount(LandingLayout, { global: { plugins: [router] } })
}

const navLink = (wrapper: Awaited<ReturnType<typeof mountAt>>, label: string) =>
  wrapper.findAll('header nav a').find((a) => a.text() === label)!

describe('LandingLayout', () => {
  // One wording for signing up across the public pages' buttons.
  it('names the header\'s sign-up button Start free', async () => {
    const wrapper = await mountAt('/')
    const signUp = wrapper.findAll('header a[href="/sign-up"]').map((a) => a.text())
    expect(signUp.length).toBeGreaterThan(0)
    expect(signUp.every((t) => t === 'Start free')).toBe(true)
  })

  it('keeps Start free in the bar on a phone, outside the closed menu', async () => {
    const wrapper = await mountAt('/blog/some-post')
    expect(wrapper.find('#mobile-menu').exists()).toBe(false)
    const startFree = wrapper.find('[data-test="mobile-start-free"]')
    expect(startFree.attributes('href')).toBe('/sign-up')
    expect(startFree.classes()).toContain('md:hidden')
    expect(startFree.classes()).toContain('min-[360px]:block')
  })

  it('highlights Blog in the nav on a blog post', async () => {
    const wrapper = await mountAt('/blog/some-post')
    expect(navLink(wrapper, 'Blog').classes()).toContain('font-medium')
  })

  it('highlights Blog in the nav on the blog list', async () => {
    const wrapper = await mountAt('/blog')
    expect(navLink(wrapper, 'Blog').classes()).toContain('font-medium')
  })

  it('groups the footer links under Product, Monitoring, Resources and Company', async () => {
    const columns = (await mountAt('/')).findAll('footer nav').map((nav) => ({
      title: nav.find('h2').text(),
      links: nav.findAll('a').map((a) => a.text()),
    }))
    expect(columns.map((c) => c.title)).toEqual(['Product', 'Monitoring', 'Resources', 'Company'])
    expect(columns[0].links).toEqual(['Pricing', 'Docs', 'FAQ', 'Changelog', 'Sign in', 'Sign up'])
    expect(columns[3].links).toContain('About')
  })

  it('links the free checkers from the footer', async () => {
    const hrefs = (await mountAt('/')).findAll('footer nav a').map((a) => a.attributes('href'))
    expect(hrefs).toContain('/tools/ssl-checker')
    expect(hrefs).toContain('/tools/domain-expiry-checker')
    expect(hrefs).toContain('/tools/dns-lookup')
    expect(hrefs).toContain('/tools/cron-expression')
  })

  it('links every monitor type page from the footer', async () => {
    const hrefs = (await mountAt('/')).findAll('footer nav a').map((a) => a.attributes('href'))
    for (const path of [
      '/cron-monitoring',
      '/uptime-monitoring',
      '/ssl-monitoring',
      '/domain-expiry-monitoring',
      '/port-monitoring',
      '/dns-monitoring',
    ])
      expect(hrefs).toContain(path)
  })

  it('links each alternative page from the footer', async () => {
    const hrefs = (await mountAt('/')).findAll('footer nav a').map((a) => a.attributes('href'))
    for (const path of [
      '/alternatives/healthchecks-io',
      '/alternatives/uptimerobot',
      '/alternatives/cronitor',
    ])
      expect(hrefs).toContain(path)
  })

  it("links the footer's bottom row to Checkmeup's own status page and GitHub", async () => {
    const hrefs = (await mountAt('/'))
      .findAll('footer > div > div:last-child a')
      .map((a) => a.attributes('href'))
    expect(hrefs).toContain('/status/checkmeup-net')
    expect(hrefs).toContain('https://github.com/checkmeup/checkmeup')
  })

  it('leaves Blog unhighlighted on another page', async () => {
    const wrapper = await mountAt('/docs')
    expect(navLink(wrapper, 'Blog').classes()).not.toContain('font-medium')
    expect(navLink(wrapper, 'Docs').classes()).toContain('font-medium')
  })

  describe('theme', () => {
    const root = document.documentElement

    beforeEach(() => {
      useTheme().setTheme('dark')
    })

    it('shows the light logo and no theme switch', async () => {
      const wrapper = await mountAt('/')
      for (const img of wrapper.findAll('img[alt="Checkmeup"]'))
        expect(img.attributes('src')).toBe('/img/logo-light.svg')
      expect(wrapper.find('button[aria-label*="theme"]').exists()).toBe(false)
    })

    it('turns the page light while mounted and gives back the saved theme after, without saving light', async () => {
      const wrapper = await mountAt('/')
      expect(root.dataset.theme).toBe('light')
      expect(root.hasAttribute('data-showcase')).toBe(true)

      wrapper.unmount()
      expect(root.dataset.theme).toBe('dark')
      expect(root.hasAttribute('data-showcase')).toBe(false)
      expect(localStorage.getItem('theme')).toBe('dark')
    })

    it('stays light when the next public page mounts before the last one unmounts', async () => {
      const leaving = await mountAt('/')
      const arriving = await mountAt('/pricing')
      leaving.unmount()
      expect(root.dataset.theme).toBe('light')
      arriving.unmount()
      expect(root.dataset.theme).toBe('dark')
    })
  })
})
