<script setup lang="ts">
import { RouterLink } from 'vue-router'
import UrlStartForm from '@/components/UrlStartForm.vue'

// The closing call to action on marketing pages: a deep green panel, the
// page's last stop before the footer, its headline beside the way in. On the
// homepage that's the hero's URL field again, with its note and its line for
// a cron job, as the hero has them; elsewhere the sign-up button. No top padding: the section above ends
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
      class="grid items-center gap-8 rounded-2xl lg:grid-cols-[minmax(0,1fr)_auto] lg:gap-12 bg-[image:var(--cta-panel)] px-6 py-10 sm:px-12 sm:py-12"
    >
      <div class="flex max-w-reading flex-col gap-3">
        <h2 class="text-hero font-semibold text-[var(--surface)]">
          {{ title }}
        </h2>
        <p class="text-lead text-[var(--color-green-100)]/80">{{ subtitle }}</p>
      </div>
      <div v-if="urlForm" class="flex flex-col gap-3 lg:w-[440px]">
        <UrlStartForm
          input-id="cta-url"
          step="banner-sign-up"
          note="Free for 10 monitors, no card."
          dark
        />
        <RouterLink
          to="/sign-up"
          class="self-start text-sm text-[var(--color-green-100)]/80 hover:text-[var(--color-green-100)] hover:underline hit-area"
          >Cron job? Get its ping URL →</RouterLink
        >
      </div>
      <RouterLink
        v-else
        to="/sign-up"
        class="justify-self-start rounded-lg bg-[var(--surface)] px-7 py-3 text-md font-semibold text-[var(--color-green-900)] shadow-[var(--shadow-card)] transition-colors hover:bg-[var(--surface)]/88"
      >
        Start free
      </RouterLink>
    </div>
  </section>
</template>
