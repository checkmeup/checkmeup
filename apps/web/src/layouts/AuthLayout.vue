<script setup lang="ts">
import { computed, onMounted, onUnmounted } from 'vue'
import { enterShowcase, leaveShowcase, useTheme } from '@/lib/theme'
import OwnStatusStrip from '@/components/OwnStatusStrip.vue'

// The sign-up, sign-in and password pages are the step after a public page,
// so they keep its light showcase look (PRD theme) rather than switching to
// the visitor's dark theme mid-funnel; public/theme-init.js paints them light
// before the first paint. Accepting new terms happens inside the app, signed
// in, so it keeps the visitor's own theme.
// statusStrip: checkmeup.net's live uptime under the card, on sign-up only,
// where the visitor is still deciding; a returning user signing in needs no
// convincing.
const props = withDefaults(defineProps<{ showcase?: boolean; statusStrip?: boolean }>(), {
  showcase: true,
  statusStrip: false,
})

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
  <main class="relative min-h-screen flex items-center justify-center px-4 bg-[var(--bg)]">
    <!-- The way back to the site, spelled out: the logo links home too, but
         nothing says so. Public pages only; in the app there is no site to
         go back to. -->
    <RouterLink
      v-if="showcase"
      to="/"
      class="hit-area absolute top-4 left-4 inline-flex items-center gap-1 text-ui text-[var(--text-dim)] hover:text-[var(--text-strong)] sm:top-6 sm:left-6 rounded-sm focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--accent)]"
    >
      <svg width="14" height="14" viewBox="0 0 16 16" fill="none" aria-hidden="true">
        <path d="M10 3.5 5.5 8l4.5 4.5" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" />
      </svg>
      Back to home
    </RouterLink>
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

      <!-- Under the form on sign-up, checkmeup.net's own uptime, live: a
           monitoring service showing it is up while the visitor decides. The
           legal links on every public page; accepting terms in the app keeps
           just the card. -->
      <template v-if="showcase">
        <OwnStatusStrip v-if="statusStrip" :example-on-failure="false" class="px-1" />
        <nav aria-label="Legal" class="flex justify-center gap-5 text-xs text-[var(--text-muted)]">
          <RouterLink to="/privacy" class="hit-area hover:text-[var(--text-strong)] rounded-sm focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--accent)]">Privacy</RouterLink>
          <RouterLink to="/terms" class="hit-area hover:text-[var(--text-strong)] rounded-sm focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--accent)]">Terms</RouterLink>
        </nav>
      </template>
    </div>
  </main>
</template>
