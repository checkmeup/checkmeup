<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import { enterShowcase, leaveShowcase, useTheme } from '@/lib/theme'

// The sign-up, sign-in and password pages are the step after a public page,
// so they keep its light showcase look (PRD theme) rather than switching to
// the visitor's dark theme mid-funnel; public/theme-init.js paints them light
// before the first paint. Accepting new terms happens inside the app, signed
// in, so it keeps the visitor's own theme.
const props = withDefaults(defineProps<{ showcase?: boolean }>(), { showcase: true })

const { logo } = useTheme()
onMounted(() => {
  if (props.showcase) enterShowcase()
})
onUnmounted(() => {
  if (props.showcase) leaveShowcase()
})
</script>

<template>
  <div class="min-h-screen flex items-center justify-center px-4 bg-[var(--bg)]">
    <div class="w-full max-w-[400px] space-y-8 py-12">
      <!-- Logo -->
      <div class="flex justify-center">
        <RouterLink to="/">
          <img :src="logo" alt="Checkmeup" class="h-8" />
        </RouterLink>
      </div>

      <!-- Card -->
      <div class="space-y-4 rounded-2xl border border-[var(--border)] p-7">
        <slot />
      </div>
    </div>
  </div>
</template>
