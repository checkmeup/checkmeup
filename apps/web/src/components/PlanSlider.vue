<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { SliderRange, SliderRoot, SliderThumb, SliderTrack } from 'radix-vue'
import PlanTable from '@/components/PlanTable.vue'
import { planRows, plans } from '@/content/home'

// How many monitors the visitor needs, and the plan table with the smallest
// plan that fits tinted. The slider moves through fixed stops rather than
// 10–1000 in even steps, where everything under 100 would be a sliver.
const STOPS = [10, 20, 30, 50, 75, 100, 150, 200, 300, 500, 750, 1000]
const stop = ref([STOPS.indexOf(30)])
const monitors = computed(() => STOPS[stop.value[0]])
// "1,000", as the table and the copy write it.
const monitorsLabel = computed(() => monitors.value.toLocaleString('en-US'))

// Each plan's monitor limit, from the comparison's Monitors row. Without that
// row nothing fits, and the table keeps the plans' own highlight.
const limits =
  planRows.find((r) => r.label === 'Monitors')?.values.map((v) => Number(v.replace(/,/g, ''))) ?? []
const fitting = computed(() => plans[limits.findIndex((limit) => limit >= monitors.value)])
const fits = computed(() => fitting.value?.name)
// What the fitting plan costs, beside its name, so the label answers "how much".
const fitsPrice = computed(() => {
  const price = fitting.value?.price
  return price === undefined ? '' : price === 0 ? 'free' : `$${price}/mo`
})

// Radix's slider only once mounted. Rendered without an element, as in the
// prerender, it adds a hidden number input holding the stop's index, a stray
// "2" beside "30 monitors → Solo" that no attribute of ours reaches. Until
// then a still track, as radix's own server render shows (its thumb hidden).
const mounted = ref(false)
onMounted(() => {
  mounted.value = true
})
const filled = computed(() => (stop.value[0] / (STOPS.length - 1)) * 100)
</script>

<template>
  <div class="flex flex-col gap-5">
    <div
      class="flex flex-col gap-3 rounded-xl border border-[var(--border)] bg-[var(--surface)] px-5 py-4 shadow-[var(--shadow-card)] sm:flex-row sm:items-center sm:gap-6"
    >
      <label id="plan-slider-label" class="text-sm whitespace-nowrap text-[var(--text)]">
        <span class="font-mono font-semibold text-[var(--text-strong)] tabular-nums">{{
          monitorsLabel
        }}</span>
        monitors →
        <span class="font-semibold text-[var(--accent)]">{{ fits }}</span
        ><span v-if="fitsPrice" data-testid="plan-slider-price" class="text-[var(--text-dim)]">
          · {{ fitsPrice }}</span
        >
      </label>
      <SliderRoot
        v-if="mounted"
        v-model="stop"
        :min="0"
        :max="STOPS.length - 1"
        :step="1"
        aria-labelledby="plan-slider-label"
        class="relative flex h-6 w-full touch-none items-center select-none"
      >
        <SliderTrack class="relative h-1.5 grow rounded-full bg-[var(--surface-subtle)]">
          <SliderRange class="absolute h-full rounded-full bg-[var(--accent)]" />
        </SliderTrack>
        <SliderThumb
          aria-label="Monitors you need"
          :aria-valuetext="`${monitorsLabel} monitors`"
          class="hit-area block h-6 w-6 rounded-full border-2 border-[var(--accent)] bg-[var(--surface)] shadow-[var(--shadow-card)] hover:cursor-grab focus-visible:ring-2 focus-visible:ring-[var(--accent)] focus-visible:outline-none"
        />
      </SliderRoot>
      <div
        v-else
        data-testid="plan-slider-still"
        aria-hidden="true"
        class="relative flex h-6 w-full items-center"
      >
        <div class="relative h-1.5 grow rounded-full bg-[var(--surface-subtle)]">
          <div
            class="absolute h-full rounded-full bg-[var(--accent)]"
            :style="{ left: 0, right: `${100 - filled}%` }"
          ></div>
        </div>
      </div>
    </div>
    <PlanTable :fits="fits" />
  </div>
</template>
