<script setup lang="ts">
import { RouterLink } from 'vue-router'

// The closing call to action on marketing pages: a big left-aligned headline
// beside the sign-up button, between hairlines. `framed` lines it up with a
// page whose sections keep their content in a 1140px column (HomeView).
defineProps<{
  title: string
  subtitle: string
  framed?: boolean
}>()
</script>

<template>
  <section class="border-t border-[var(--border)]">
    <div
      class="flex flex-wrap items-end justify-between gap-8 py-20"
      :class="framed ? 'mx-auto max-w-page px-5 sm:px-10' : 'mx-auto max-w-page px-4 sm:px-6'"
    >
      <div class="flex flex-col gap-3">
        <h2
          class="text-hero font-semibold text-[var(--text-strong)]"
        >
          {{ title }}
        </h2>
        <p class="text-lead text-[var(--text-dim)]">{{ subtitle }}</p>
      </div>
      <RouterLink
        to="/sign-up"
        class="rounded-lg bg-[var(--accent)] px-7 py-3 text-md font-semibold text-[var(--on-accent)] transition-colors hover:bg-[var(--accent-hover)]"
      >
        Create free account →
      </RouterLink>
    </div>
  </section>
</template>
