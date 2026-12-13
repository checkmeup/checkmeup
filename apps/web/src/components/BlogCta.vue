<script setup lang="ts">
import { RouterLink } from 'vue-router'

// A blog post's call to action: the closing banner of the marketing pages
// (CtaBanner.vue), its deep green panel and white button, sized for the
// reading column, with a promise written for the post it ends.
defineProps<{
  title: string
  text: string
  to?: string
  linkText?: string
}>()
</script>

<template>
  <aside
    class="my-10 flex flex-col gap-6 rounded-2xl bg-[image:var(--cta-panel)] px-6 py-8 sm:px-8"
    data-test="blog-cta"
  >
    <div class="flex flex-col gap-2.5">
      <p class="text-title font-semibold text-[var(--surface)]">{{ title }}</p>
      <p class="text-base text-[var(--color-green-100)]/80">{{ text }}</p>
    </div>
    <div class="flex flex-col gap-2">
      <div class="flex flex-wrap items-center gap-x-6 gap-y-3">
        <RouterLink
          to="/sign-up"
          class="rounded-lg bg-[var(--surface)] px-6 py-3 text-md font-semibold text-[var(--color-green-900)] shadow-[var(--shadow-card)] transition-colors hover:bg-[var(--surface)]/88 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--color-green-100)]"
        >
          Start free
        </RouterLink>
        <RouterLink
          v-if="to && linkText"
          :to="to"
          class="text-sm text-[var(--color-green-100)]/80 hover:text-[var(--color-green-100)] hover:underline hit-area focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--color-green-100)]"
          >{{ linkText }} →</RouterLink
        >
      </div>
      <span class="text-ui text-[var(--color-green-100)]/70">Free for 10 monitors, no card.</span>
    </div>
  </aside>
</template>
