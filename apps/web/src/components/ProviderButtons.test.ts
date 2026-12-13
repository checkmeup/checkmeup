import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { ref } from 'vue'
import ProviderButtons from './ProviderButtons.vue'

const providers = ref<string[] | undefined>([])
vi.mock('@/composables/useAuthProviders', () => ({ useAuthProviders: () => ({ data: providers }) }))
vi.mock('vue-router', () => ({
  useRoute: () => ({ query: { monitor: 'uptime', target: 'https://a.com' } }),
}))

describe('ProviderButtons', () => {
  beforeEach(() => localStorage.clear())

  it('shows a button for each provider that is on, carrying the hand-off', () => {
    providers.value = ['google', 'github']
    const links = mount(ProviderButtons).findAll('a')
    expect(links.map((a) => a.text())).toEqual(['Continue with Google', 'Continue with GitHub'])
    expect(links[0].attributes('href')).toBe(
      '/api/v1/auth/oauth/google/start?monitor=uptime&target=https%3A%2F%2Fa.com',
    )
  })

  it('puts the provider this browser last used first, marked', () => {
    localStorage.setItem('last_sign_in', 'github')
    providers.value = ['google', 'github']
    const links = mount(ProviderButtons).findAll('a')
    expect(links.map((a) => a.text())).toEqual(['Continue with GitHub Last used', 'Continue with Google'])
  })

  it('shows nothing when no provider is on', () => {
    providers.value = []
    expect(mount(ProviderButtons).find('[data-testid="provider-buttons"]').exists()).toBe(false)
  })
})
