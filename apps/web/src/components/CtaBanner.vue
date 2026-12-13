<script setup lang="ts">
import { RouterLink } from 'vue-router'
import UrlStartForm from '@/components/UrlStartForm.vue'

// The closing call to action on marketing pages: a dark panel, the page's
// last stop before the footer, its headline beside the way in. On the
// homepage that's the hero's URL field again, since the subtitle asks for a
// URL; elsewhere the sign-up button. No top padding: the section above ends
// on its own, and both together left a blank band twice the usual gap.
withDefaults(
  defineProps<{
    title: string
    subtitle: string
    urlForm?: boolean
  }>(),
  { urlForm: false },
)
</script>

<template>
  <section class="mx-auto max-w-page px-4 pb-16 sm:px-6 sm:pb-20">
    <div
      class="grid items-center gap-8 rounded-2xl lg:grid-cols-[minmax(0,1fr)_auto] lg:gap-12 bg-[var(--terminal-bg)] px-6 py-12 sm:px-12 sm:py-14"
    >
      <div class="flex max-w-reading flex-col gap-3">
        <h2 class="text-hero font-semibold text-[var(--terminal-text)]">
          {{ title }}
        </h2>
        <p class="text-lead text-[var(--terminal-dim)]">{{ subtitle }}</p>
      </div>
      <UrlStartForm
        v-if="urlForm"
        input-id="cta-url"
        step="banner-sign-up"
        dark
        class="lg:w-[440px]"
      />
      <RouterLink
        v-else
        to="/sign-up"
        class="justify-self-start rounded-lg bg-[var(--color-green-300)] px-7 py-3 text-md font-semibold text-[var(--terminal-bg)] transition-colors hover:bg-[var(--color-green-100)]"
      >
        Start free
      </RouterLink>
    </div>
  </section>
</template>
