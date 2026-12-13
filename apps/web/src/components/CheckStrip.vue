<script setup lang="ts">
import { computed } from 'vue'
import {
  TooltipContent,
  TooltipPortal,
  TooltipProvider,
  TooltipRoot,
  TooltipTrigger,
} from 'radix-vue'

interface Check {
  ok: boolean | null
  slow?: boolean
  label?: string
}

// One tick per check, oldest on the left: the run of recent results at a
// glance. `ok: null` is an empty slot (no check there), and a `label` becomes
// the tick's tooltip. `narrowLast` keeps only the newest that many ticks on
// phone-width screens, where 90 ticks would be hairlines. `unit` names what a
// tick stands for in the summary: a check, or a day, as on a status page's strip.
const props = withDefaults(
  defineProps<{
    checks: Check[]
    size?: 'sm' | 'lg'
    narrowLast?: number
    unit?: 'checks' | 'days'
  }>(),
  { size: 'lg', narrowLast: undefined, unit: 'checks' },
)

const failed = computed(() => props.checks.filter((c) => c.ok === false).length)
const total = computed(() => props.checks.filter((c) => c.ok !== null).length)
const summary = computed(() => {
  if (props.unit === 'days') {
    return failed.value === 0
      ? `No outage in the last ${total.value} days`
      : `${failed.value} of the last ${total.value} days had an outage`
  }
  return failed.value === 0
    ? `Last ${total.value} checks all passed`
    : `${failed.value} of the last ${total.value} checks failed`
})

function color(c: Check) {
  if (c.ok === null) return 'var(--tick-empty)'
  if (!c.ok) return 'var(--status-down)'
  return c.slow ? 'var(--status-degraded)' : 'var(--tick-up)'
}

function hiddenWhenNarrow(i: number) {
  return props.narrowLast !== undefined && i < props.checks.length - props.narrowLast
}
</script>

<template>
  <div
    role="img"
    :aria-label="summary"
    class="flex"
    :class="size === 'lg' ? 'h-11 gap-[3px]' : 'h-[18px] gap-0.5'"
  >
    <!-- Inside the root, which keeps the attributes a parent passes. No
         delay: moving along the strip reads day after day, as a native title
         tooltip couldn't. -->
    <TooltipProvider :delay-duration="0" :skip-delay-duration="0">
      <template v-for="(c, i) in checks" :key="i">
        <TooltipRoot v-if="c.label">
          <TooltipTrigger as-child>
            <span
              :aria-label="c.label"
              class="min-w-px flex-1 rounded-xs transition-colors duration-300 ease-out motion-reduce:transition-none"
              :class="{ 'max-sm:hidden': hiddenWhenNarrow(i) }"
              :style="{ backgroundColor: color(c) }"
            ></span>
          </TooltipTrigger>
          <TooltipPortal>
            <TooltipContent
              side="top"
              :side-offset="6"
              class="z-50 rounded-md bg-[var(--text-strong)] px-2 py-1 font-mono text-xs whitespace-nowrap text-[var(--bg)] shadow-[var(--shadow-card)]"
            >
              {{ c.label }}
            </TooltipContent>
          </TooltipPortal>
        </TooltipRoot>
        <span
          v-else
          class="min-w-px flex-1 rounded-xs"
          :class="{ 'max-sm:hidden': hiddenWhenNarrow(i) }"
          :style="{ backgroundColor: color(c) }"
        ></span>
      </template>
    </TooltipProvider>
  </div>
</template>
