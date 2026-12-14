import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'
import { i18n } from '../i18n'
import PasswordField from './PasswordField.vue'

function mountField() {
  return mount(PasswordField, {
    props: { modelValue: 'secret-1', id: 'pw' },
    global: { plugins: [i18n] },
    attachTo: document.body,
  })
}

afterEach(() => {
  document.body.innerHTML = ''
})

describe('PasswordField', () => {
  it('shows the password only while the eye button is held', async () => {
    const wrapper = mountField()
    const input = wrapper.find('input')
    const button = wrapper.find('button.password-toggle')

    expect(input.attributes('type')).toBe('password')

    await button.trigger('pointerdown')
    expect(input.attributes('type')).toBe('text')

    await button.trigger('pointerup')
    expect(input.attributes('type')).toBe('password')
    wrapper.unmount()
  })

  it('hides again when the finger slides off the button', async () => {
    const wrapper = mountField()
    const input = wrapper.find('input')

    await wrapper.find('button.password-toggle').trigger('pointerdown')
    expect(input.attributes('type')).toBe('text')

    await wrapper.find('button.password-toggle').trigger('pointerleave')
    expect(input.attributes('type')).toBe('password')
    wrapper.unmount()
  })

  it('also works from the keyboard with Space', async () => {
    const wrapper = mountField()
    const input = wrapper.find('input')
    const button = wrapper.find('button.password-toggle')

    await button.trigger('keydown', { key: ' ' })
    expect(input.attributes('type')).toBe('text')

    await button.trigger('keyup', { key: ' ' })
    expect(input.attributes('type')).toBe('password')
    wrapper.unmount()
  })

  it('emits v-model updates while typing', async () => {
    const wrapper = mountField()
    const input = wrapper.find('input')
    await input.setValue('new-secret')
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual(['new-secret'])
    wrapper.unmount()
  })

  it('is a submit-safe button, not a form submit control', () => {
    const wrapper = mountField()
    expect(wrapper.find('button').attributes('type')).toBe('button')
    wrapper.unmount()
  })
})
