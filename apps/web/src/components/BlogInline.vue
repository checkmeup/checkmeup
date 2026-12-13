<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { inlineSegments } from '@/lib/inlineLinks'

// A blog paragraph's or list item's text, its `[anchor](/path)` links made
// links: a site path through the router, a URL elsewhere in a new tab.
const props = defineProps<{ text: string }>()
const segments = computed(() => inlineSegments(props.text))
const linkClass =
  'text-[var(--accent)] underline decoration-[var(--accent)]/40 underline-offset-[3px] transition-colors hover:decoration-[var(--accent)]'
</script>

<template>
  <template v-for="(s, i) in segments" :key="i"
    ><RouterLink v-if="'to' in s && !s.external" :to="s.to" :class="linkClass">{{
      s.text
    }}</RouterLink
    ><a
      v-else-if="'to' in s"
      :href="s.to"
      target="_blank"
      rel="noopener noreferrer"
      :class="linkClass"
      >{{ s.text }}</a
    ><template v-else>{{ s.text }}</template></template
  >
</template>
