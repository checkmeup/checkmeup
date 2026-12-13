<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import CheckStrip from '@/components/CheckStrip.vue'
import StatusLabel from '@/components/StatusLabel.vue'
import { ownStatusSlug, ownStatusTitle } from '@/content/home'
import { liveStrip, stripTotals, type StatusSummary } from '@/lib/statusSummary'
import { statsLine } from '@/lib/platformStats'
import { usePlatformStats } from '@/composables/usePlatformStats'

// checkmeup.net's own status page, live: the proof, beside its badge in the
// status pages section, that the page above is a real one. While it loads
// (and in the prerendered HTML, which has no backend) it's a skeleton of the
// same size, so nothing jumps and no made-up status flashes before the real
// one. Only if the request fails (like a local dev database without that
// page) does it fall back to an example: eighty-nine good days, then one down.
// exampleOnFailure false: render nothing instead, where an example's red day
// would read as a real outage (under the sign-in form).
const props = withDefaults(defineProps<{ exampleOnFailure?: boolean }>(), { exampleOnFailure: true })

const example = Array.from({ length: 90 }, (_, i) => ({ ok: i !== 89 }))
const skeleton = Array.from({ length: 90 }, () => ({ ok: null }))

// Codacy's ESLint can't resolve the @/ import and reads StatusSummary as
// any; vue-tsc resolves it, so the union is not redundant.
// eslint-disable-next-line @typescript-eslint/no-redundant-type-constituents
const summary = ref<StatusSummary | null>(null)
const failed = ref(false)
const live = computed(() => (summary.value ? liveStrip(summary.value) : null))

// Above the strip: its uptime, over the 90 days a wide screen shows and the
// 30 a phone does. Its response time stays in the day tooltips only:
// checkmeup.net checks itself from the same host, so an average of a few ms
// says more about that than about the site.
const totals = computed(() =>
  summary.value
    ? { wide: stripTotals(summary.value, 90), narrow: stripTotals(summary.value, 30) }
    : null,
)

// Under the strip: Checkmeup's platform totals, where they're big enough.
const { data: platformStats } = usePlatformStats()
const stats = computed(() => (platformStats.value ? statsLine(platformStats.value) : null))

onMounted(async () => {
  try {
    const res = await fetch(`/status/${ownStatusSlug}/summary.json`)
    if (res.ok) summary.value = (await res.json()) as StatusSummary
    else failed.value = true
  } catch {
    failed.value = true
  }
})
</script>

<template>
  <!-- checkmeup.net's own status: a skeleton while it loads, then live;
       the example job only if it can't load. Phones show the last 30
       days: 90 ticks in ~360px are hairlines. -->
  <div
    v-if="!failed || props.exampleOnFailure"
    class="flex min-w-0 flex-col gap-3"
    :aria-busy="!live && !failed"
  >
    <div class="flex flex-col gap-1">
      <div class="flex flex-wrap items-center justify-between gap-3 text-sm">
        <span v-if="!failed">
          <a
            :href="`/status/${ownStatusSlug}`"
            class="font-semibold text-[var(--text-strong)] hover:underline"
            >{{ summary?.title ?? ownStatusTitle }}</a
          >
          <span class="text-[var(--text-dim)]"> · live</span>
        </span>
        <span v-else>
          <span class="font-semibold text-[var(--text-strong)]">acme-shop.com</span>
          <span class="text-[var(--text-dim)]"> · Uptime · example</span>
        </span>
        <StatusLabel v-if="live" :tone="live.tone" :label="live.label" />
        <StatusLabel v-else-if="failed" tone="down" label="Down" />
        <span
          v-else
          class="h-[18px] w-40 rounded-full bg-[var(--tick-empty)] motion-safe:animate-pulse"
          ><span class="sr-only">90-day history</span></span
        >
      </div>
      <!-- The strip's own numbers. A fixed line height, and a skeleton of
           it while loading, so nothing shifts when they arrive. -->
      <p class="min-h-5 text-sm leading-5 text-[var(--text-dim)]">
        <template v-if="totals">
          <span
            v-for="(t, size) in totals"
            :key="size"
            :class="size === 'narrow' ? 'sm:hidden' : 'max-sm:hidden'"
          >
            <template v-if="t.uptime !== undefined"
              ><strong class="font-semibold text-[var(--text-strong)]">{{ t.uptime }}%</strong>
              uptime ·
            </template>
            last {{ size === 'narrow' ? 30 : 90 }} days
          </span>
        </template>
        <span v-else-if="failed"
          >last <span class="sm:hidden">30</span><span class="max-sm:hidden">90</span> days</span
        >
        <span
          v-else
          class="block h-5 w-72 max-w-full rounded-sm bg-[var(--tick-empty)] motion-safe:animate-pulse"
        ></span>
      </p>
    </div>
    <a
      v-if="live"
      :href="`/status/${ownStatusSlug}`"
      :aria-label="`${summary?.title} status page`"
      class="block rounded-sm transition-opacity hover:opacity-85"
    >
      <CheckStrip :checks="live.checks" :narrow-last="30" unit="days" />
    </a>
    <CheckStrip v-else-if="failed" :checks="example" :narrow-last="30" unit="days" />
    <CheckStrip
      v-else
      aria-hidden="true"
      class="motion-safe:animate-pulse"
      :checks="skeleton"
      :narrow-last="30"
    />
    <!-- Date labels, with Checkmeup-wide totals between them; on phones
         the totals wrap to their own line below. -->
    <div class="flex flex-wrap justify-between gap-x-6 gap-y-1 text-xs text-[var(--text-muted)]">
      <span><span class="sm:hidden">30</span><span class="max-sm:hidden">90</span> days ago</span>
      <span class="text-center max-sm:order-last max-sm:w-full max-sm:text-left">{{ stats }}</span>
      <span>Today</span>
    </div>
  </div>
</template>
