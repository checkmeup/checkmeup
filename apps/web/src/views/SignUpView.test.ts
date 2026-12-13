import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import SignUpView from './SignUpView.vue'
import { findFaqCategory } from '@/faq/faqs'

// The provider buttons fetch through vue-query; ProviderButtons.test.ts covers them.
vi.mock('@/components/ProviderButtons.vue', () => ({ default: { template: '<div />' } }))


const pushMock = vi.fn()
const replaceMock = vi.fn()
let routeQuery: Record<string, string> = {}

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushMock, replace: replaceMock }),
  useRoute: () => ({ params: {}, query: routeQuery }),
}))

vi.mock('@/layouts/AuthLayout.vue', () => ({
  default: { name: 'AuthLayout', template: '<div><slot /></div>' },
}))

const { postMock, ApiError } = vi.hoisted(() => {
  class ApiError extends Error {
    status: number
    code: string
    constructor(status: number, message: string, code = '') {
      super(message)
      this.name = 'ApiError'
      this.status = status
      this.code = code
    }
  }
  return { postMock: vi.fn(), ApiError }
})

vi.mock('@/api/client', () => ({
  api: { get: vi.fn(), post: postMock, put: vi.fn(), patch: vi.fn(), delete: vi.fn() },
  ApiError,
}))

const authStoreMock = {
  user: null as unknown,
  setUser: vi.fn(),
  clear: vi.fn(),
}

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => authStoreMock,
}))

const { trackSignUpMock } = vi.hoisted(() => ({ trackSignUpMock: vi.fn() }))
vi.mock('@/lib/analytics', () => ({ trackSignUp: trackSignUpMock }))

const { countFunnelStepMock } = vi.hoisted(() => ({ countFunnelStepMock: vi.fn() }))
vi.mock('@/lib/funnel', () => ({ countFunnelStep: countFunnelStepMock }))

async function fillForm(
  wrapper: ReturnType<typeof mount>,
  email: string,
  password: string,
  accept = true,
) {
  await wrapper.find('#email').setValue(email)
  await wrapper.find('#password').setValue(password)
  if (accept) {
    await wrapper.find('input[type="checkbox"]').setValue(true)
  }
}

beforeEach(() => {
  authStoreMock.user = null
  routeQuery = {}
})

afterEach(() => {
  vi.clearAllMocks()
})

describe('SignUpView', () => {
  it('renders the sign-up form', () => {
    const wrapper = mount(SignUpView, {
      global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
    })

    expect(wrapper.text()).toContain('Create account')
    expect(wrapper.find('#email').exists()).toBe(true)
    expect(wrapper.find('#password').exists()).toBe(true)
    expect(wrapper.find('input[type="checkbox"]').exists()).toBe(true)
  })

  it('counts the form as opened when it mounts, whatever link led here', () => {
    mount(SignUpView, {
      global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
    })

    expect(countFunnelStepMock).toHaveBeenCalledWith('sign-up')
  })

  it('keeps the submit button enabled before terms are accepted, so a submit says what is missing', () => {
    const wrapper = mount(SignUpView, {
      global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
    })
    expect(wrapper.find('button[type="submit"]').attributes('disabled')).toBeUndefined()
  })

  it('says why a Google or GitHub sign-up came back refused', () => {
    routeQuery = { oauth_error: 'failed', provider: 'github' }
    const wrapper = mount(SignUpView, {
      global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
    })
    expect(wrapper.find('[role="alert"]').text()).toBe("Signing in with GitHub didn't finish. Try again.")
    expect(replaceMock).toHaveBeenCalledExactlyOnceWith({ query: {} })
  })

  it('shows a validation error when the password is shorter than 8 characters', async () => {
    const wrapper = mount(SignUpView, {
      global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
    })

    await fillForm(wrapper, 'a@b.com', 'short')
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()

    expect(wrapper.text()).toContain('Password must be at least 8 characters.')
    expect(postMock).not.toHaveBeenCalled()
  })

  it('shows a validation error when terms are not accepted', async () => {
    const wrapper = mount(SignUpView, {
      global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
    })

    await fillForm(wrapper, 'a@b.com', 'password123', false)
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()

    expect(wrapper.text()).toContain('You must accept the Terms of Service and Privacy Policy.')
    expect(postMock).not.toHaveBeenCalled()
  })

  it('submits the form, sets the user, and navigates to the dashboard on success', async () => {
    const user = {
      id: 'u1',
      email: 'a@b.com',
      orgId: 'o1',
      termsVersion: '1',
      termsAcceptedAt: '2026-06-01',
      needsTermsAcceptance: false,
    }
    postMock.mockResolvedValueOnce(user)
    const wrapper = mount(SignUpView, {
      global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
    })

    await fillForm(wrapper, 'a@b.com', 'password123')
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()

    expect(postMock).toHaveBeenCalledExactlyOnceWith('/api/v1/auth/sign-up', {
      email: 'a@b.com',
      password: 'password123',
      acceptedTerms: true,
    })
    expect(authStoreMock.setUser).toHaveBeenCalledExactlyOnceWith(user)
    expect(pushMock).toHaveBeenCalledExactlyOnceWith({ name: 'dashboard', query: {} })
    expect(trackSignUpMock).toHaveBeenCalledOnce()
  })

  it("carries a DNS or cron checker's hand-off on to the dashboard", async () => {
    routeQuery = { monitor: 'dns', target: 'example.com' }
    postMock.mockResolvedValueOnce({ id: 'u1', email: 'a@b.com', orgId: 'o1' })
    const wrapper = mount(SignUpView, {
      global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
    })

    expect(wrapper.text()).toContain("Next, you'll set up the monitor for example.com.")
    await fillForm(wrapper, 'a@b.com', 'password123')
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()

    expect(pushMock).toHaveBeenCalledExactlyOnceWith({
      name: 'dashboard',
      query: { monitor: 'dns', target: 'example.com' },
    })
    expect(postMock).toHaveBeenCalledOnce()
  })

  // A paid plan's button on a public page carries the plan here, and on to
  // that plan's checkout once the account exists (lib/planChoice.ts).
  it("names the paid plan picked and opens its checkout after sign-up", async () => {
    routeQuery = { plan: 'solo' }
    postMock.mockResolvedValueOnce({ id: 'u1', email: 'a@b.com', orgId: 'o1' })
    const wrapper = mount(SignUpView, {
      global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
    })

    expect(wrapper.find('[data-testid="plan-choice"]').text().replace(/\s+/g, ' ')).toBe(
      'Free to start, no card. Next, the checkout for Solo, $9 a month.',
    )
    await fillForm(wrapper, 'a@b.com', 'password123')
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()

    expect(pushMock).toHaveBeenCalledExactlyOnceWith({ name: 'billing', query: { upgrade: 'solo' } })
  })

  it('lets a monitor hand-off win over a plan picked on the way', async () => {
    routeQuery = { plan: 'solo', monitor: 'dns', target: 'example.com' }
    postMock.mockResolvedValueOnce({ id: 'u1', email: 'a@b.com', orgId: 'o1' })
    const wrapper = mount(SignUpView, {
      global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
    })

    await fillForm(wrapper, 'a@b.com', 'password123')
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()

    expect(pushMock).toHaveBeenCalledExactlyOnceWith({
      name: 'dashboard',
      query: { monitor: 'dns', target: 'example.com' },
    })
  })

  it('shows an account-exists message on a 409 error', async () => {
    postMock.mockRejectedValueOnce(new ApiError(409, 'conflict'))
    const wrapper = mount(SignUpView, {
      global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
    })

    await fillForm(wrapper, 'a@b.com', 'password123')
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()

    expect(wrapper.text()).toContain('An account with this email already exists.')
    expect(authStoreMock.setUser).not.toHaveBeenCalled()
    expect(pushMock).not.toHaveBeenCalled()
    expect(trackSignUpMock).not.toHaveBeenCalled()
  })

  it('shows a generic error message on a non-409 failure', async () => {
    postMock.mockRejectedValueOnce(new Error('network down'))
    const wrapper = mount(SignUpView, {
      global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
    })

    await fillForm(wrapper, 'a@b.com', 'password123')
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()

    expect(wrapper.text()).toContain('Something went wrong. Please try again.')
  })

  it('shows a loading label while submitting', async () => {
    let resolvePost: (value: unknown) => void = () => {}
    postMock.mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          resolvePost = resolve
        }),
    )
    const wrapper = mount(SignUpView, {
      global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
    })

    await fillForm(wrapper, 'a@b.com', 'password123')
    await wrapper.find('form').trigger('submit.prevent')

    expect(wrapper.find('button[type="submit"]').text()).toBe('Creating account…')

    resolvePost({
      id: 'u1',
      email: 'a@b.com',
      orgId: 'o1',
      termsVersion: null,
      termsAcceptedAt: null,
      needsTermsAcceptance: false,
    })
    await flushPromises()
  })
  it('links to the Getting started section of the FAQ', () => {
    const wrapper = mount(SignUpView, {
      global: {
        stubs: { RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' } },
      },
    })

    const link = wrapper.find('a[href="/faq#getting-started"]')
    expect(link.exists()).toBe(true)
    expect(findFaqCategory('getting-started')?.label).toBe('Getting started')
  })

  describe('with a monitor handed on from a free checker', () => {
    const user = {
      id: 'u1',
      email: 'a@b.com',
      orgId: 'o1',
      termsVersion: '1',
      termsAcceptedAt: '2026-06-01',
      needsTermsAcceptance: false,
    }

    async function signUp() {
      const wrapper = mount(SignUpView, {
        global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
      })
      await fillForm(wrapper, 'a@b.com', 'password123')
      await wrapper.find('form').trigger('submit.prevent')
      await flushPromises()
      return wrapper
    }

    it('says which domain it will watch', () => {
      routeQuery = { monitor: 'domain', target: 'example.com' }
      const wrapper = mount(SignUpView, {
        global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
      })

      expect(wrapper.text()).toContain("We'll watch the domain example.com")
      expect(wrapper.text()).not.toContain('Free for 10 monitors, no card.')
    })

    it('says which certificate it will watch', () => {
      routeQuery = { monitor: 'ssl', target: 'www.example.com' }
      const wrapper = mount(SignUpView, {
        global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
      })

      expect(wrapper.text()).toContain("We'll watch the SSL certificate of www.example.com")
    })

    it('creates the domain monitor right after the account and opens it', async () => {
      routeQuery = { monitor: 'domain', target: 'example.com' }
      postMock.mockResolvedValueOnce(user).mockResolvedValueOnce({ id: 'm1' })

      await signUp()

      expect(postMock).toHaveBeenNthCalledWith(2, '/api/v1/monitors/domain/', {
        name: 'example.com',
        domain: 'example.com',
      })
      expect(pushMock).toHaveBeenCalledExactlyOnceWith({
        name: 'domain-monitor-detail',
        params: { id: 'm1' },
      })
      expect(trackSignUpMock).toHaveBeenCalledOnce()
    })

    it('creates the SSL monitor right after the account and opens it', async () => {
      routeQuery = { monitor: 'ssl', target: 'www.example.com' }
      postMock.mockResolvedValueOnce(user).mockResolvedValueOnce({ id: 'm2' })

      await signUp()

      expect(postMock).toHaveBeenNthCalledWith(2, '/api/v1/monitors/ssl/', {
        name: 'www.example.com',
        hostname: 'www.example.com',
      })
      expect(pushMock).toHaveBeenCalledExactlyOnceWith({
        name: 'ssl-monitor-detail',
        params: { id: 'm2' },
      })
    })

    it('creates the uptime monitor right after the account and opens it', async () => {
      routeQuery = { monitor: 'uptime', target: 'https://example.com/health' }
      postMock.mockResolvedValueOnce(user).mockResolvedValueOnce({ id: 'm3' })

      const wrapper = await signUp()

      expect(wrapper.text()).toContain(
        "We'll check https://example.com/health every 5 minutes and email you if it goes down; add Telegram or Slack any time.",
      )
      expect(postMock).toHaveBeenNthCalledWith(
        2,
        '/api/v1/monitors/uptime/',
        expect.objectContaining({ url: 'https://example.com/health', intervalMins: 5 }),
      )
      expect(pushMock).toHaveBeenCalledExactlyOnceWith({
        name: 'uptime-monitor-detail',
        params: { id: 'm3' },
      })
    })

    it('opens the dashboard with the hand-off when the monitor cannot be created', async () => {
      routeQuery = { monitor: 'domain', target: 'www.example.com' }
      postMock
        .mockResolvedValueOnce(user)
        .mockRejectedValueOnce(new ApiError(400, 'enter an apex domain', 'bad_request'))

      const wrapper = await signUp()

      expect(authStoreMock.setUser).toHaveBeenCalledExactlyOnceWith(user)
      expect(pushMock).toHaveBeenCalledExactlyOnceWith({
        name: 'dashboard',
        query: { monitor: 'domain', target: 'www.example.com' },
      })
      expect(wrapper.text()).not.toContain('Something went wrong')
    })

    it('ignores a monitor that is not a hostname or of an unknown type', async () => {
      for (const query of [
        { monitor: 'domain', target: 'not a host' },
        { monitor: 'port', target: 'example.com' },
        { monitor: 'ssl', target: 'localhost' },
      ]) {
        routeQuery = query
        postMock.mockResolvedValueOnce(user)

        const wrapper = await signUp()

        expect(wrapper.text()).toContain('Free for 10 monitors, no card.')
        expect(postMock).toHaveBeenCalledOnce()
        expect(pushMock).toHaveBeenCalledExactlyOnceWith({ name: 'dashboard', query: {} })
        vi.clearAllMocks()
        wrapper.unmount()
      }
    })
  })
})
