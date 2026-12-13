<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { activeSectionIndex } from '@/lib/activeSection'

// The sidebar of a long showcase page (docs, FAQ): a link to each section,
// the one being read marked. A column beside the content on a wide screen,
// sticky and scrolling on its own when taller than the window; a strip that
// scrolls across above it on a phone.
const props = defineProps<{
  sections: { id: string; label: string }[]
}>()

// The line under the sticky header that a section's top reaches when a link
// here scrolls to it (scroll-mt-24 is 96px), with some slack.
const HEADER_BAND = 120

const active = ref(props.sections[0]?.id)
const box = ref<HTMLElement>()
let frame = 0

// Browser-only, so it runs from mount (prerender safety, design.md §6).
function findActive() {
  frame = 0
  const doc = document.documentElement
  const atEnd = window.innerHeight + window.scrollY >= doc.scrollHeight - 2
  const tops = props.sections.map(
    (s) => document.getElementById(s.id)?.getBoundingClientRect().top ?? Infinity,
  )
  const section = props.sections.at(activeSectionIndex(tops, HEADER_BAND, atEnd))
  if (section) active.value = section.id
}

function onScroll() {
  if (!frame) frame = requestAnimationFrame(findActive)
}

// Keep the marked link in view inside the sidebar: down the column on a wide
// screen, across the strip on a phone.
watch(active, (id) => {
  const el = box.value
  const link = el?.querySelector<HTMLElement>(`a[href="#${id}"]`)
  if (!el || !link) return
  if (link.offsetTop < el.scrollTop) el.scrollTop = link.offsetTop
  else if (link.offsetTop + link.offsetHeight > el.scrollTop + el.clientHeight)
    el.scrollTop = link.offsetTop + link.offsetHeight - el.clientHeight
  if (link.offsetLeft < el.scrollLeft) el.scrollLeft = link.offsetLeft
  else if (link.offsetLeft + link.offsetWidth > el.scrollLeft + el.clientWidth)
    el.scrollLeft = link.offsetLeft + link.offsetWidth - el.clientWidth
})

onMounted(() => {
  findActive()
  window.addEventListener('scroll', onScroll, { passive: true })
})

onBeforeUnmount(() => {
  window.removeEventListener('scroll', onScroll)
  cancelAnimationFrame(frame)
})
</script>

<template>
  <nav class="flex-shrink-0 lg:w-56">
    <div
      ref="box"
      class="relative -mx-1 flex gap-1 overflow-x-auto px-1 pb-2 lg:sticky lg:top-24 lg:max-h-[calc(100dvh-7rem)] lg:flex-col lg:overflow-y-auto lg:pb-0"
    >
      <a
        v-for="s in sections"
        :key="s.id"
        :href="`#${s.id}`"
        :aria-current="active === s.id ? 'location' : undefined"
        class="whitespace-nowrap rounded-md px-3 py-2 text-sm font-medium transition-colors"
        :class="
          active === s.id
            ? 'bg-[var(--surface-raised)] text-[var(--text-strong)]'
            : 'text-[var(--text-dim)] hover:bg-[var(--surface-raised)] hover:text-[var(--text)]'
        "
      >
        {{ s.label }}
      </a>
    </div>
  </nav>
</template>
