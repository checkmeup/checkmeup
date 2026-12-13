<script setup lang="ts">
import { computed, onMounted, onUnmounted } from 'vue'
import { enterShowcase, leaveShowcase, useTheme } from '@/lib/theme'

// The sign-up, sign-in and password pages are the step after a public page,
// so they keep its light showcase look (PRD theme) rather than switching to
// the visitor's dark theme mid-funnel; public/theme-init.js paints them light
// before the first paint. Accepting new terms happens inside the app, signed
// in, so it keeps the visitor's own theme.
const props = withDefaults(defineProps<{ showcase?: boolean }>(), { showcase: true })

// The showcase is always light, so its wordmark is the light one whatever the
// visitor's own theme; accepting terms in the app follows that theme.
const { logo: themeLogo } = useTheme()
const logo = computed(() => (props.showcase ? '/img/logo-light.svg' : themeLogo.value))
onMounted(() => {
  if (props.showcase) enterShowcase()
})
onUnmounted(() => {
  if (props.showcase) leaveShowcase()
})
</script>

<template>
  <main class="min-h-screen flex items-center justify-center px-4 bg-[var(--bg)]">
    <div class="w-full max-w-narrow space-y-8 py-12">
      <!-- Logo -->
      <div class="flex justify-center">
        <RouterLink to="/" class="rounded-sm focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--accent)]">
          <img :src="logo" alt="Checkmeup" class="h-8" />
        </RouterLink>
      </div>

      <!-- Card -->
      <div
        class="space-y-4 rounded-xl border border-[var(--border)] bg-[var(--surface)] p-7 shadow-[var(--shadow-card)]"
      >
        <slot />
      </div>
    </div>
  </main>
</template>
