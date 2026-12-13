import { afterEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import BlogPostView from './BlogPostView.vue'
import { postsMeta, articlesMeta, releasesMeta, getPost } from '@/blog/posts'

const flushHead = () => new Promise((resolve) => setTimeout(resolve, 0))

const routeParams = { slug: '' }

vi.mock('vue-router', () => ({
  // Trailing slash on purpose: the canonical tag must still come out
  // slash-less (see the canonical test below).
  useRoute: () => ({ params: routeParams, path: `/blog/${routeParams.slug}/` }),
  RouterLink: { name: 'RouterLink', props: ['to'], template: '<a><slot /></a>' },
}))

vi.mock('@/layouts/LandingLayout.vue', () => ({
  default: { name: 'LandingLayout', template: '<div><slot /></div>' },
}))

// @unhead/vue ties head entries (script/meta tags) to the mounting
// component's lifecycle — leaving a wrapper mounted across tests lets one
// test's JSON-LD/robots tags leak into the next test's document.head
// assertions, so every wrapper gets unmounted here rather than per-test.
const mountedWrappers: ReturnType<typeof mount>[] = []
async function mountLoaded(slug: string) {
  routeParams.slug = slug
  const wrapper = mount(BlogPostView)
  mountedWrappers.push(wrapper)
  // onMounted's async loadPost() hasn't resolved yet right after mount() —
  // getPost() goes through a real (unmocked) dynamic import() of the post's
  // own chunk, which can take more than one microtask tick to settle, unlike
  // a plain awaited promise — poll until the loading state actually clears
  // instead of assuming a fixed number of flushes/ticks is enough.
  await vi.waitFor(() => {
    if ((wrapper.vm as unknown as { loading: boolean }).loading) throw new Error('still loading')
  })
  await wrapper.vm.$nextTick()
  return wrapper
}

afterEach(() => {
  mountedWrappers.splice(0).forEach((wrapper) => wrapper.unmount())
  vi.clearAllMocks()
})

describe('BlogPostView', () => {
  it('renders the matched post title, date, read time, and excerpt', async () => {
    const meta = postsMeta[0]
    const wrapper = await mountLoaded(meta.slug)

    expect(wrapper.text()).toContain(meta.title)
    expect(wrapper.text()).toContain(meta.date)
    expect(wrapper.text()).toContain(meta.readTime)
    expect(wrapper.text()).toContain(meta.excerpt)
  })

  it('renders paragraph and heading content blocks', async () => {
    // Metadata alone doesn't say what content blocks a post has — load each
    // full post (cheap in a test env, no real network) to find one with
    // both a paragraph and an h2 to assert against.
    let post
    for (const m of postsMeta) {
      const candidate = await getPost(m.slug)
      if (
        candidate?.content.some((b) => b.type === 'p') &&
        candidate?.content.some((b) => b.type === 'h2')
      ) {
        post = candidate
        break
      }
    }
    const wrapper = await mountLoaded(post!.slug)

    const firstParagraph = post!.content.find((b) => b.type === 'p')
    const firstH2 = post!.content.find((b) => b.type === 'h2')

    expect(wrapper.text()).toContain(firstParagraph!.text)
    expect(wrapper.text()).toContain(firstH2!.text)
  })

  it('renders a link block as a link to its page', async () => {
    const wrapper = await mountLoaded('domain-expiry-monitoring')

    const link = wrapper
      .findAllComponents({ name: 'RouterLink' })
      .find((l) => l.props('to') === '/tools/domain-expiry-checker')
    expect(link?.text()).toContain('domain expiry checker')
  })

  it('shows a not-found message for an unknown slug', async () => {
    const wrapper = await mountLoaded('this-slug-does-not-exist')

    expect(wrapper.text()).toContain("doesn't exist, or it moved without telling anyone")
  })

  it('links back to the blog list and homepage from the not-found state', async () => {
    const wrapper = await mountLoaded('this-slug-does-not-exist')

    const links = wrapper.findAllComponents({ name: 'RouterLink' })
    const targets = links.map((link) => link.props('to'))
    expect(targets).toContain('/blog')
    expect(targets).toContain('/')
  })

  it('does not render post content when the slug is not found', async () => {
    const wrapper = await mountLoaded('this-slug-does-not-exist')

    expect(wrapper.find('article').exists()).toBe(false)
  })

  it('renders a sign-up CTA link for a matched post', async () => {
    const meta = postsMeta[0]
    const wrapper = await mountLoaded(meta.slug)

    const links = wrapper.findAllComponents({ name: 'RouterLink' })
    const cta = links.find((c) => c.props('to') === '/sign-up')
    expect(cta).toBeTruthy()
  })

  it('emits Article JSON-LD for a matched post', async () => {
    const meta = postsMeta[0]
    await mountLoaded(meta.slug)
    await flushHead()

    const script = document.head.querySelector('script[type="application/ld+json"]')
    expect(script).toBeTruthy()
    const schema = JSON.parse(script!.innerHTML)
    expect(schema['@type']).toBe('Article')
    expect(schema.headline).toBe(meta.title)
    expect(schema.datePublished).toMatch(/^\d{4}-\d{2}-\d{2}$/)
    expect(schema.author).toEqual({
      '@type': 'Person',
      name: 'Andrew Molyuk',
      url: 'https://checkmeup.net/about',
    })
  })

  it("dates the JSON-LD by the post's own day, east of UTC too", async () => {
    await mountLoaded('mcp-server-monitoring-guide')
    await flushHead()

    const script = document.head.querySelector('script[type="application/ld+json"]')
    expect(JSON.parse(script!.innerHTML).datePublished).toBe('2026-12-12')
  })

  it('keys the JSON-LD script, so the browser takes over the prerendered one', async () => {
    await mountLoaded('mcp-server-monitoring-guide')
    await flushHead()

    const scripts = document.head.querySelectorAll('script[type="application/ld+json"]')
    expect(scripts).toHaveLength(1)
    expect(scripts[0].getAttribute('data-hid')).toBe('article-schema')
  })

  it('shows code with its language, a copy button, and focusable for keyboard scrolling', async () => {
    const wrapper = await mountLoaded('mcp-server-monitoring-guide')

    const block = wrapper.find('[data-test="blog-code"]')
    expect(block.text()).toContain('Shell')
    expect(block.find('button').text()).toBe('Copy')
    expect(block.find('pre').attributes('tabindex')).toBe('0')
  })

  const robotsContent = () =>
    document.head.querySelector('meta[name="robots"]')?.getAttribute('content')

  it('emits a slash-less canonical URL even when visited with a trailing slash', async () => {
    const meta = postsMeta[0]
    await mountLoaded(meta.slug)
    await flushHead()

    const canonical = document.head.querySelector('link[rel="canonical"]')
    expect(canonical?.getAttribute('href')).toBe(`https://checkmeup.net/blog/${meta.slug}`)
  })

  it('ends every article with its own call to action', async () => {
    for (const meta of articlesMeta) {
      const post = await getPost(meta.slug)
      const last = post!.content[post!.content.length - 1]
      expect(last.type, meta.slug).toBe('cta')
    }
  })

  it("shows an article's call to action as a panel with the sign-up and its page, and no second button at the foot", async () => {
    const wrapper = await mountLoaded('ssl-certificate-expired-story')

    const panel = wrapper.find('[data-test="blog-cta"]')
    expect(panel.exists()).toBe(true)
    expect(panel.text()).toContain('Free for 10 monitors, no card.')
    const targets = wrapper.findAllComponents({ name: 'RouterLink' }).map((l) => l.props('to'))
    expect(targets.filter((to) => to === '/sign-up')).toHaveLength(1)
    expect(targets).toContain('/ssl-monitoring')
  })

  it('gives every article a topic, for its Read next', () => {
    for (const meta of articlesMeta) expect(meta.topic, meta.slug).toBeTruthy()
  })

  it('lists three more articles under an article, on its topic first', async () => {
    const wrapper = await mountLoaded('github-actions-cron-monitoring-guide')

    const next = wrapper.findAll('[data-test="read-next"]')
    expect(next).toHaveLength(3)
    const targets = wrapper
      .findAllComponents({ name: 'RouterLink' })
      .filter((l) => l.attributes('data-test') === 'read-next')
      .map((l) => l.props('to'))
    expect(targets).toContain('/blog/cron-job-monitoring-guide')
    expect(targets).toContain('/blog/mcp-server-monitoring-guide')
    expect(targets).not.toContain('/blog/github-actions-cron-monitoring-guide')
  })

  it('lists no Read next under a release-notes post', async () => {
    const wrapper = await mountLoaded(releasesMeta[0].slug)

    expect(wrapper.find('[data-test="read-next"]').exists()).toBe(false)
  })

  it('gives every article a search description of 155 characters or fewer', () => {
    for (const meta of articlesMeta) {
      expect(meta.description?.length ?? 0, meta.slug).toBeGreaterThan(0)
      expect(meta.description!.length, meta.slug).toBeLessThanOrEqual(155)
    }
  })

  it("uses the article's description, not its excerpt, as the meta description", async () => {
    await mountLoaded(articlesMeta[0].slug)
    await flushHead()

    expect(document.head.querySelector('meta[name="description"]')?.getAttribute('content')).toBe(
      articlesMeta[0].description,
    )
  })

  it('marks an article indexable', async () => {
    await mountLoaded(articlesMeta[0].slug)
    await flushHead()

    expect(robotsContent()).toBe('index, follow')
  })

  it('marks a release-notes post noindex but still followed', async () => {
    await mountLoaded(releasesMeta[0].slug)
    await flushHead()

    expect(robotsContent()).toBe('noindex, follow')
  })

  it('marks an unknown slug noindex', async () => {
    await mountLoaded('this-slug-does-not-exist')
    await flushHead()

    expect(robotsContent()).toBe('noindex')
  })

  it('links an article back to the blog list', async () => {
    const wrapper = await mountLoaded(articlesMeta[0].slug)

    // The back links, top and foot; the post's own text may link anywhere,
    // the changelog included (three-days-to-mvp's call to action does).
    const back = wrapper
      .findAllComponents({ name: 'RouterLink' })
      .filter((l) => l.text().includes('All posts') || l.text().includes('All releases'))
    expect(back).toHaveLength(2)
    expect(back.map((l) => l.props('to'))).toEqual(['/blog', '/blog'])
    expect(back.every((l) => l.text().includes('All posts'))).toBe(true)
  })

  it('links a release-notes post back to the changelog', async () => {
    const wrapper = await mountLoaded(releasesMeta[0].slug)

    const targets = wrapper.findAllComponents({ name: 'RouterLink' }).map((l) => l.props('to'))
    expect(targets).toContain('/changelog')
    expect(targets).not.toContain('/blog')
    expect(wrapper.text()).toContain('All releases')
  })

  it('emits no JSON-LD script for an unknown slug', async () => {
    await mountLoaded('this-slug-does-not-exist')
    await flushHead()

    expect(document.head.querySelector('script[type="application/ld+json"]')).toBeFalsy()
  })
})
