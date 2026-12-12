<script setup lang="ts">
import { computed, ref } from 'vue'
import { SliderRange, SliderRoot, SliderThumb, SliderTrack } from 'radix-vue'
import PlanTable from '@/components/PlanTable.vue'
import { planRows, plans } from '@/content/home'

// How many monitors the visitor needs, and the plan table with the smallest
// plan that fits tinted. The slider moves through fixed stops rather than
// 10–1000 in even steps, where everything under 100 would be a sliver.
const STOPS = [10, 20, 30, 50, 75, 100, 150, 200, 300, 500, 750, 1000]
const stop = ref([STOPS.indexOf(30)])
const monitors = computed(() => STOPS[stop.value[0]])

// Each plan's monitor limit, from the comparison's Monitors row. Without that
// row nothing fits, and the table keeps the plans' own highlight.
const limits = planRows.find((r) => r.label === 'Monitors')?.values.map(Number) ?? []
const fits = computed(() => plans[limits.findIndex((limit) => limit >= monitors.value)]?.name)
</script>

<template>
  <div class="flex flex-col gap-5">
    <div
      class="flex flex-col gap-3 rounded-xl border border-[var(--border)] bg-[var(--surface)] px-5 py-4 shadow-[var(--shadow-card)] sm:flex-row sm:items-center sm:gap-6"
    >
      <label id="plan-slider-label" class="text-sm whitespace-nowrap text-[var(--text)]">
        <span class="font-mono font-semibold text-[var(--text-strong)] tabular-nums">{{
          monitors
        }}</span>
        monitors →
        <span class="font-semibold text-[var(--accent)]">{{ fits }}</span>
      </label>
      <SliderRoot
        v-model="stop"
        :min="0"
        :max="STOPS.length - 1"
        :step="1"
        aria-labelledby="plan-slider-label"
        class="relative flex h-5 w-full touch-none items-center select-none"
      >
        <SliderTrack class="relative h-1.5 grow rounded-full bg-[var(--surface-subtle)]">
          <SliderRange class="absolute h-full rounded-full bg-[var(--accent)]" />
        </SliderTrack>
        <SliderThumb
          :aria-valuetext="`${monitors} monitors`"
          class="block h-5 w-5 rounded-full border-2 border-[var(--accent)] bg-[var(--surface)] shadow-[var(--shadow-card)] hover:cursor-grab focus-visible:ring-2 focus-visible:ring-[var(--accent)] focus-visible:outline-none"
        />
      </SliderRoot>
    </div>
    <PlanTable :fits="fits" />
  </div>
</template>
