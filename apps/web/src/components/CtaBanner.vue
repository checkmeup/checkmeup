<script setup lang="ts">
import { RouterLink } from 'vue-router'

// The closing call to action on marketing pages: a big left-aligned headline
// beside the sign-up button, between hairlines. `framed` is for a page whose
// sections already sit in a centred column (HomeView's 1140px frame): it
// keeps that column's inset instead of centring a 1200px one of its own.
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
      :class="framed ? 'px-5 sm:px-10' : 'mx-auto max-w-[1200px] px-4 sm:px-6'"
    >
      <div class="flex flex-col gap-3">
        <h2
          class="text-[34px] leading-[1.05] font-semibold tracking-[-0.04em] text-[var(--text-strong)] sm:text-[48px]"
        >
          {{ title }}
        </h2>
        <p class="text-[17px] text-[var(--text-dim)]">{{ subtitle }}</p>
      </div>
      <RouterLink
        to="/sign-up"
        class="rounded-[10px] bg-[var(--accent)] px-7 py-3 text-[15px] font-semibold text-[var(--on-accent)] transition-colors hover:bg-[var(--accent-hover)]"
      >
        Create free account →
      </RouterLink>
    </div>
  </section>
</template>
