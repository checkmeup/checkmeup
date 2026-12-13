<script setup lang="ts">
import { ref } from 'vue'
import Input from './Input.vue'

// A password field with Show / Hide (critique F13), for mistyping on a phone.
// aria-* and other attributes go to the input, not the wrapper.
defineOptions({ inheritAttrs: false })

defineProps<{
  modelValue?: string
  id?: string
  placeholder?: string
  autocomplete?: string
  required?: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const shown = ref(false)
</script>

<template>
  <div class="relative">
    <Input
      v-bind="$attrs"
      :id="id"
      :model-value="modelValue"
      :type="shown ? 'text' : 'password'"
      :placeholder="placeholder"
      :autocomplete="autocomplete"
      :required="required"
      class="pr-16"
      @update:model-value="emit('update:modelValue', $event)"
    />
    <button
      type="button"
      class="absolute inset-y-1 right-1 cursor-pointer rounded-md px-2.5 text-ui font-medium text-[var(--text-dim)] hover:text-[var(--text-strong)] focus-visible:ring-2 focus-visible:ring-[var(--accent)] focus-visible:outline-none"
      :aria-label="shown ? 'Hide password' : 'Show password'"
      @click="shown = !shown"
    >
      {{ shown ? 'Hide' : 'Show' }}
    </button>
  </div>
</template>
