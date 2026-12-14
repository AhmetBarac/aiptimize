<script setup lang="ts">
import { onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'

const props = withDefaults(
  defineProps<{
    modelValue: string
    id: string
    autocomplete?: string
    placeholder?: string
    required?: boolean
    minlength?: number
    /** Use the monospaced face, for tokens and serial-like secrets. */
    mono?: boolean
  }>(),
  { autocomplete: 'current-password' },
)

const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
const { t } = useI18n()

// Revealed only while the eye button is held down. Pointer events cover mouse
// and touch; the window-level release listeners catch a finger that slides off
// the button, so the password never stays in plain text by accident.
const revealed = ref(false)

function show(): void {
  if (revealed.value) return
  revealed.value = true
  window.addEventListener('pointerup', hide, { once: true })
  window.addEventListener('pointercancel', hide, { once: true })
}

function hide(): void {
  revealed.value = false
}

function onKey(event: KeyboardEvent, down: boolean): void {
  if (event.key !== ' ' && event.key !== 'Enter') return
  event.preventDefault()
  if (down) {
    show()
  } else {
    hide()
  }
}

function onInput(event: Event): void {
  emit('update:modelValue', (event.target as HTMLInputElement).value)
}

onBeforeUnmount(() => {
  window.removeEventListener('pointerup', hide)
  window.removeEventListener('pointercancel', hide)
})
</script>

<template>
  <div class="password-field">
    <input
      :id="props.id"
      :value="props.modelValue"
      class="form-control"
      :class="{ mono: props.mono }"
      :type="revealed ? 'text' : 'password'"
      :autocomplete="props.autocomplete"
      :placeholder="props.placeholder"
      :required="props.required"
      :minlength="props.minlength"
      autocapitalize="none"
      spellcheck="false"
      @input="onInput"
    />
    <button
      type="button"
      class="password-toggle"
      :aria-label="t('common.passwordShow')"
      :aria-pressed="revealed"
      :title="t('common.passwordShow')"
      @pointerdown.prevent="show"
      @pointerup="hide"
      @pointerleave="hide"
      @pointercancel="hide"
      @keydown="(event) => onKey(event, true)"
      @keyup="(event) => onKey(event, false)"
      @blur="hide"
    >
      <i class="bi" :class="revealed ? 'bi-eye-slash' : 'bi-eye'" aria-hidden="true"></i>
    </button>
  </div>
</template>
