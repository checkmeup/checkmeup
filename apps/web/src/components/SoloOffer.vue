<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { plans, planRows } from '@/content/home'

// The Solo offer a Hobby org sees at the two moments it outgrows Hobby on
// status pages: wanting a page for a second client, and wanting its own name
// instead of "Powered by Checkmeup" on the page a client sees. The button
// goes to /billing?upgrade=solo, which opens Solo's checkout straight away.
const props = defineProps<{
  reason: 'second-page' | 'branding'
}>()

const soloIndex = plans.findIndex((p) => p.name === 'Solo')
const soloPrice = plans[soloIndex].price
function soloValue(label: string) {
  return planRows.find((r) => r.label === label)?.values[soloIndex] ?? ''
}
const soloPages = soloValue('Status pages')
const soloMonitors = soloValue('Monitors')

const heading = computed(() =>
  props.reason === 'second-page'
    ? 'A status page for every client'
    : 'Show your clients your name, not ours',
)

const body = computed(() =>
  props.reason === 'second-page'
    ? `Hobby includes one status page. Solo gives you ${soloPages}, each without the "Powered by Checkmeup" footer, plus ${soloMonitors} monitors and 1-minute checks.`
    : `Solo hides "Powered by Checkmeup" and the FAQ/Terms/Privacy links, so the page reads as yours. It also gives you ${soloPages} status pages, ${soloMonitors} monitors and 1-minute checks.`,
)
</script>

<template>
  <div
    class="flex flex-col gap-3 rounded-[14px] border border-[var(--cta-border)] bg-[var(--accent-wash-dim)] p-4 sm:flex-row sm:items-center sm:justify-between"
    data-testid="solo-offer"
  >
    <div class="text-sm">
      <p class="font-semibold text-[var(--text-strong)]">{{ heading }}</p>
      <p class="mt-1 text-[var(--text-dim)]">{{ body }}</p>
    </div>
    <RouterLink
      :to="{ path: '/billing', query: { upgrade: 'solo' } }"
      class="inline-flex h-9 flex-shrink-0 items-center self-start rounded-lg bg-[var(--accent)] px-4 text-sm font-semibold whitespace-nowrap text-[var(--on-accent)] transition-colors hover:bg-[var(--accent-hover)] sm:self-center"
    >
      Upgrade to Solo · ${{ soloPrice }}/mo
    </RouterLink>
  </div>
</template>
