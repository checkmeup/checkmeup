<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import { normalizeUrl } from '@/lib/monitorIntent'
import { countFunnelStep, type FunnelStep } from '@/lib/funnel'

// The homepage's call to action (PRD onboarding): the URL typed goes on to
// sign-up, which starts the account with an uptime monitor on it. The hero
// holds one, and the closing banner another, on its dark panel.
const props = withDefaults(
  defineProps<{
    // The input's id, unique on the page.
    inputId: string
    // The funnel step a sent URL counts as: the hero's and the banner's apart.
    step: Extract<FunnelStep, 'hero-sign-up' | 'banner-sign-up'>
    // On the closing banner's dark panel: a light button and error text.
    dark?: boolean
    // The line under the field, if any.
    note?: string
  }>(),
  { dark: false, note: undefined },
)

const router = useRouter()
const url = ref('')
const urlError = ref('')

function startMonitoring() {
  const target = normalizeUrl(url.value)
  if (!target) {
    urlError.value = 'Type a website address, like yourclient.com.'
    return
  }
  urlError.value = ''
  countFunnelStep(props.step)
  void router.push({ path: '/sign-up', query: { monitor: 'uptime', target } })
}

const noteId = `${props.inputId}-note`
</script>

<template>
  <form
    class="flex w-full max-w-[480px] flex-col gap-2.5"
    novalidate
    :data-test="`${inputId}-form`"
    @submit.prevent="startMonitoring"
  >
    <label :for="inputId" class="sr-only">Your website's address</label>
    <div class="flex flex-col gap-2 sm:flex-row">
      <Input
        :id="inputId"
        v-model="url"
        @input="urlError = ''"
        type="url"
        placeholder="yourclient.com"
        autocomplete="url"
        class="h-11 bg-[var(--surface)] text-base shadow-[var(--shadow-card)] aria-invalid:border-[var(--status-down)] sm:flex-1"
        :aria-invalid="urlError ? 'true' : undefined"
        :aria-describedby="note ? noteId : undefined"
      />
      <Button
        type="submit"
        size="lg"
        :class="
          dark
            ? 'px-6 text-md bg-[var(--color-green-300)] text-[var(--terminal-bg)] hover:bg-[var(--color-green-100)] focus-visible:ring-[var(--color-green-300)] focus-visible:ring-offset-[var(--terminal-bg)]'
            : 'px-6 text-md'
        "
        >Start monitoring</Button
      >
    </div>
    <p
      v-if="urlError"
      role="alert"
      class="text-ui"
      :class="dark ? 'text-[var(--terminal-down)]' : 'text-[var(--status-down)]'"
      :data-test="`${inputId}-error`"
    >
      {{ urlError }}
    </p>
    <p
      v-if="note"
      :id="noteId"
      class="text-ui"
      :class="dark ? 'text-[var(--terminal-dim)]' : 'text-[var(--text-dim)]'"
    >
      {{ note }}
    </p>
  </form>
</template>
