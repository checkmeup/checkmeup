import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import PasswordInput from './PasswordInput.vue'

describe('PasswordInput', () => {
  it('shows and hides the password', async () => {
    const wrapper = mount(PasswordInput, { props: { id: 'pw', modelValue: 'secret' } })
    const input = () => wrapper.find('input')
    expect(input().attributes('type')).toBe('password')

    await wrapper.find('button').trigger('click')
    expect(input().attributes('type')).toBe('text')
    expect(wrapper.find('button').attributes('aria-label')).toBe('Hide password')

    await wrapper.find('button').trigger('click')
    expect(input().attributes('type')).toBe('password')
  })

  it('puts aria attributes on the input, not the wrapper', () => {
    const wrapper = mount(PasswordInput, { attrs: { 'aria-invalid': 'true' } })
    expect(wrapper.find('input').attributes('aria-invalid')).toBe('true')
    expect(wrapper.attributes('aria-invalid')).toBeUndefined()
  })

  it('does not submit the form', () => {
    expect(mount(PasswordInput).find('button').attributes('type')).toBe('button')
  })
})
