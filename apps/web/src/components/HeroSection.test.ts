import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import HeroSection from './HeroSection.vue'

const RouterLinkStub = { name: 'RouterLink', props: ['to'], template: '<a><slot /></a>' }

const pushMock = vi.fn()
vi.mock('vue-router', async (importOriginal) => ({
  ...(await importOriginal<typeof import('vue-router')>()),
  useRouter: () => ({ push: pushMock }),
}))

function mountHero() {
  return mount(HeroSection, {
    global: {
      stubs: { RouterLink: RouterLinkStub },
    },
  })
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('HeroSection URL field', () => {
  beforeEach(() => {
    pushMock.mockClear()
    vi.stubGlobal(
      'fetch',
      vi.fn(() => new Promise(() => {})),
    )
  })

  it('hands the URL typed on to sign-up as an uptime monitor', async () => {
    const sendBeacon = vi.fn(() => true)
    vi.stubGlobal('navigator', { sendBeacon })
    const wrapper = mountHero()

    await wrapper.find('#hero-url').setValue('YourClient.com/health')
    await wrapper.find('[data-test="hero-url-form"]').trigger('submit')

    expect(pushMock).toHaveBeenCalledExactlyOnceWith({
      path: '/sign-up',
      query: { monitor: 'uptime', target: 'https://yourclient.com/health' },
    })
    expect(sendBeacon).toHaveBeenCalledWith('/api/v1/hit?step=hero-sign-up')
    expect(wrapper.find('[data-test="hero-url-error"]').exists()).toBe(false)
  })

  it('says what is wrong with a field that is not a URL', async () => {
    const wrapper = mountHero()

    await wrapper.find('#hero-url').setValue('my website')
    await wrapper.find('[data-test="hero-url-form"]').trigger('submit')

    expect(pushMock).not.toHaveBeenCalled()
    expect(wrapper.find('[data-test="hero-url-error"]').text()).toBe(
      'Type a website address, like yourclient.com.',
    )
    expect(wrapper.find('#hero-url').attributes('aria-invalid')).toBe('true')

    // Typing again takes the error back, rather than leaving it under a
    // valid address until the next submit.
    await wrapper.find('#hero-url').setValue('yourclient.com')
    expect(wrapper.find('[data-test="hero-url-error"]').exists()).toBe(false)
    expect(wrapper.find('#hero-url').attributes('aria-invalid')).toBeUndefined()
  })
})
