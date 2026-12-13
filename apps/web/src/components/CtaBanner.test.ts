import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import CtaBanner from './CtaBanner.vue'

const RouterLinkStub = { name: 'RouterLink', props: ['to'], template: '<a><slot /></a>' }

const pushMock = vi.fn()
vi.mock('vue-router', async (importOriginal) => ({
  ...(await importOriginal<typeof import('vue-router')>()),
  useRouter: () => ({ push: pushMock }),
}))

function mountBanner(urlForm: boolean) {
  return mount(CtaBanner, {
    props: { title: 'Know before your client does.', subtitle: 'Paste a URL.', urlForm },
    global: { stubs: { RouterLink: RouterLinkStub } },
  })
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('CtaBanner', () => {
  beforeEach(() => {
    pushMock.mockClear()
  })

  // Counted apart from the hero's field, to see which one people use.
  it("sends its URL field on to sign-up as the banner's own funnel step", async () => {
    const sendBeacon = vi.fn(() => true)
    vi.stubGlobal('navigator', { sendBeacon })
    const wrapper = mountBanner(true)

    await wrapper.find('#cta-url').setValue('yourclient.com')
    await wrapper.find('[data-test="cta-url-form"]').trigger('submit')

    expect(pushMock).toHaveBeenCalledExactlyOnceWith({
      path: '/sign-up',
      query: { monitor: 'uptime', target: 'https://yourclient.com' },
    })
    expect(sendBeacon).toHaveBeenCalledExactlyOnceWith('/api/v1/hit?step=banner-sign-up')
  })

  it('links to sign-up when it holds no URL field', () => {
    const wrapper = mountBanner(false)

    expect(wrapper.find('form').exists()).toBe(false)
    const link = wrapper.findComponent({ name: 'RouterLink' })
    expect(link.text()).toBe('Start free')
    expect(link.props('to')).toBe('/sign-up')
  })
})
