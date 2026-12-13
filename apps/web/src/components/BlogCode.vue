<script setup lang="ts">
import { computed, onUnmounted, ref } from 'vue'

// A code block in a blog post, in the homepage terminal's dress
// (PingSimulator.vue): a header with the language and a Copy button, since a
// reader copies most of these into a shell or a config file. Shell lines
// wrap rather than scroll, so a long command's end (a key header, a ping
// URL) is seen, not hidden past the edge; config keeps its lines and
// scrolls, and the block takes keyboard focus so it can be scrolled.
const props = defineProps<{ lang: string; text: string }>()

const LABELS: Record<string, string> = {
  bash: 'Shell',
  dockerfile: 'Dockerfile',
  json: 'JSON',
  yaml: 'YAML',
  text: 'Text',
}
const label = computed(() => LABELS[props.lang] ?? props.lang)
const wraps = computed(() => props.lang === 'bash' || props.lang === 'text')

const copied = ref(false)
let copiedTimer: ReturnType<typeof setTimeout> | undefined

async function copy() {
  await navigator.clipboard.writeText(props.text)
  copied.value = true
  clearTimeout(copiedTimer)
  copiedTimer = setTimeout(() => {
    copied.value = false
  }, 1500)
}

onUnmounted(() => {
  clearTimeout(copiedTimer)
})
</script>

<template>
  <figure class="overflow-hidden rounded-xl bg-[var(--terminal-bg)]" data-test="blog-code">
    <figcaption
      class="flex min-h-9 items-center justify-between gap-3 bg-[var(--terminal-header)] px-5 py-1.5 font-mono text-xs text-[var(--terminal-dim)]"
    >
      <span>{{ label }}</span>
      <button
        type="button"
        :aria-label="`Copy the ${label} code`"
        class="rounded-sm px-2 py-1 text-[var(--terminal-text)] transition-colors hover:cursor-pointer hover:bg-[rgb(255_255_255/8%)] focus-visible:outline-2 focus-visible:outline-[var(--terminal-accent)] hit-area"
        @click="copy"
      >
        <span aria-live="polite">{{ copied ? 'Copied' : 'Copy' }}</span>
      </button>
    </figcaption>
    <pre
      tabindex="0"
      :aria-label="`${label} code`"
      class="p-5 font-mono text-ui text-[var(--terminal-text)] focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-[var(--terminal-accent)]"
      :class="wraps ? 'whitespace-pre-wrap break-words' : 'overflow-x-auto'"
    ><code>{{ text }}</code></pre>
  </figure>
</template>
