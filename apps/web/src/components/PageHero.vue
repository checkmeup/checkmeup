<script setup lang="ts">
// The title block that opens a marketing or content page: left-aligned on the
// page grid, with an optional eyebrow above and a lead paragraph (default
// slot) below.
defineProps<{
  title: string
  eyebrow?: string
}>()
</script>

<template>
  <section class="mx-auto max-w-page px-4 pt-16 pb-10 sm:px-6 sm:pt-24 sm:pb-12">
    <p v-if="eyebrow" class="mb-4 text-ui font-medium text-[var(--accent)]">{{ eyebrow }}</p>
    <h1
      class="max-w-4xl text-display font-semibold text-[var(--text-strong)]"
    >
      {{ title }}
    </h1>
    <div
      v-if="$slots.default"
      class="mt-4 max-w-reading text-lead text-[var(--text-dim)]"
    >
      <slot />
    </div>
  </section>
</template>
