<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { ToggleGroupItem, ToggleGroupRoot } from 'radix-vue'
import CheckStrip from '@/components/CheckStrip.vue'

// The hero's sandbox (Design System v4): the crontab line that makes a job
// report to Checkmeup, tonight's run either pinging on time or missing, and
// what each looks like in Checkmeup. An example, not live data: the live strip
// of checkmeup.net's own status page sits under the hero.
//
// The server and the prerendered page render tonight's run still waiting,
// the alert's text in the HTML but hidden, so the browser never shows the
// alert and then takes it back: that blinked as the page came alive.
type Outcome = 'waiting' | 'ok' | 'missed'
const outcome = ref<Outcome>('waiting')

// Tonight's run plays out once, when at least half the sandbox first comes
// into view: 03:05 passes with no ping, then the miss lands. Below the fold,
// as on phones, it waits for the visitor to get there. Reduced motion, or a
// browser without IntersectionObserver, shows the miss at once.
const REPLAY_DELAY_MS = 1200
const root = ref<HTMLElement | null>(null)
let replayTimer: ReturnType<typeof setTimeout> | undefined
let observer: IntersectionObserver | undefined

function miss() {
  outcome.value = 'missed'
}

onMounted(() => {
  const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  if (reduced || typeof IntersectionObserver === 'undefined' || !root.value) {
    miss()
    return
  }
  observer = new IntersectionObserver(
    (entries) => {
      if (!entries.some((e) => e.isIntersecting)) return
      observer?.disconnect()
      replayTimer = setTimeout(miss, REPLAY_DELAY_MS)
    },
    { threshold: 0.5 },
  )
  observer.observe(root.value)
})

// A single-choice group always has one pressed: clicking the pressed item
// again would otherwise clear it. A choice stops the replay for good.
function choose(value: string | string[] | undefined) {
  if (value !== 'ok' && value !== 'missed') return
  observer?.disconnect()
  clearTimeout(replayTimer)
  outcome.value = value
}

// Ninety nights, the oldest first; every earlier one pinged a few seconds
// after 03:00, so only tonight changes.
function dayName(daysAgo: number) {
  if (daysAgo === 0) return 'Tonight'
  if (daysAgo === 1) return 'Yesterday'
  return `${daysAgo} days ago`
}

// The crontab line the terminal shows, for its Copy button.
const CRON_LINE = '0 3 * * * /opt/backup.sh && curl -fsS checkmeup.net/ping/k7f2c9'
const copied = ref(false)
let copiedTimer: ReturnType<typeof setTimeout> | undefined

async function copyCronLine() {
  await navigator.clipboard.writeText(CRON_LINE)
  copied.value = true
  clearTimeout(copiedTimer)
  copiedTimer = setTimeout(() => {
    copied.value = false
  }, 1500)
}

onUnmounted(() => {
  observer?.disconnect()
  clearTimeout(replayTimer)
  clearTimeout(copiedTimer)
})

const checks = computed(() =>
  Array.from({ length: 90 }, (_, i) => {
    const daysAgo = 89 - i
    if (daysAgo === 0 && outcome.value === 'waiting')
      return { ok: null, label: 'Tonight · waiting for ping' }
    if (daysAgo === 0 && outcome.value === 'missed')
      return { ok: false, label: 'Tonight · missed by 18s' }
    const second = daysAgo === 0 ? 4 : 2 + (i % 6)
    return {
      ok: true,
      label: `${dayName(daysAgo)} · pinged at 03:00:0${second}`,
    }
  }),
)
</script>

<template>
  <div
    ref="root"
    role="group"
    aria-label="Example: a cron job and its missed-ping alert"
    class="flex min-w-0 flex-col gap-4 rounded-xl border border-[var(--border)] bg-[var(--surface)] p-4 shadow-[var(--shadow-card)] sm:p-5"
  >
    <div class="flex flex-wrap items-center justify-between gap-3">
      <span class="font-mono text-xs text-[var(--text-muted)]">nightly-backup · 0 3 * * *</span>
      <ToggleGroupRoot
        type="single"
        :model-value="outcome"
        aria-label="Tonight's run"
        class="inline-flex rounded-lg border border-[var(--border)] bg-[var(--surface-subtle)] p-0.5"
        @update:model-value="choose"
      >
        <ToggleGroupItem
          value="ok"
          class="rounded-md px-2.5 py-1 font-mono text-xs text-[var(--text-muted)] transition-colors hover:cursor-pointer hover:text-[var(--text)] data-[state=on]:bg-[var(--surface)] data-[state=on]:text-[var(--text-strong)] data-[state=on]:shadow-[var(--shadow-card)]"
        >
          Ping OK 03:00:04
        </ToggleGroupItem>
        <ToggleGroupItem
          value="missed"
          class="rounded-md px-2.5 py-1 font-mono text-xs text-[var(--text-muted)] transition-colors hover:cursor-pointer hover:text-[var(--text)] data-[state=on]:bg-[var(--surface)] data-[state=on]:text-[var(--status-down)] data-[state=on]:shadow-[var(--shadow-card)]"
        >
          Missed +18s
        </ToggleGroupItem>
      </ToggleGroupRoot>
    </div>

    <!-- The crontab, then tonight's line of the ping log. From sm up the
         type scales with the terminal's own width (cqi), so the 64-character
         crontab line fits on one line: Geist Mono is 0.6em a character, so it
         needs 38.4em, and 2.3cqi keeps that under the content width. The size
         sits on a child: cqi on the container itself would measure the next
         container up, here none, so the viewport. -->
    <div
      class="@container overflow-hidden rounded-lg bg-[var(--terminal-bg)] font-mono text-ui leading-[1.75] text-[var(--terminal-text)]"
    >
      <div
        class="flex items-center justify-between gap-3 bg-[var(--terminal-header)] px-4 py-1.5 text-xs text-[var(--terminal-dim)]"
      >
        <span>crontab -e · server-01</span>
        <button
          type="button"
          aria-label="Copy the crontab line"
          class="rounded-sm px-2 py-0.5 text-[var(--terminal-text)] transition-colors hover:cursor-pointer hover:bg-[rgb(255_255_255/8%)]"
          @click="copyCronLine"
        >
          {{ copied ? 'Copied' : 'Copy' }}
        </button>
      </div>
      <div class="px-4 py-3 sm:text-[length:clamp(10px,2.3cqi,13px)]">
        <div class="text-[var(--terminal-dim)]"># nightly database backup</div>
        <!-- One crontab line. Only on phones, where it can't fit, it
             soft-wraps like a terminal would, with a hanging indent rather
             than being cut off. A backslash would be wrong here — crontab
             has no line continuation. -->
        <div
          class="max-sm:pl-[2ch] max-sm:-indent-[2ch] max-sm:[overflow-wrap:anywhere] sm:whitespace-nowrap"
        >
          0 3 * * * /opt/backup.sh
          <span class="text-[var(--terminal-accent)]"
            >&amp;&amp; curl -fsS checkmeup.net/ping/k7f2c9</span
          >
        </div>
        <div class="mt-2 border-t border-[rgb(255_255_255/10%)] pt-2 text-[var(--terminal-dim)]">
          $ tail checkmeup/pings
        </div>
        <div
          data-testid="ping-status"
          :class="
            outcome === 'missed' ? 'text-[var(--terminal-down)]' : 'text-[var(--terminal-accent)]'
          "
        >
          <span v-if="outcome === 'waiting'" class="inline-flex items-center gap-2">
            <span
              class="h-1.5 w-1.5 flex-shrink-0 animate-pulse rounded-full bg-[var(--terminal-accent)] motion-reduce:animate-none"
            ></span>
            03:05:00 UTC · waiting for ping...
          </span>
          <template v-else-if="outcome === 'ok'">✓ 03:00:04 ping received · up</template>
          <template v-else>✗ 03:00 + 5 min grace, no ping · down</template>
        </div>
      </div>
    </div>

    <div class="flex flex-col gap-1.5">
      <CheckStrip :checks="checks" :narrow-last="30" />
      <div class="flex justify-between text-xs text-[var(--text-muted)]">
        <span><span class="sm:hidden">30</span><span class="max-sm:hidden">90</span> days ago</span>
        <span>Tonight</span>
      </div>
    </div>

    <!-- Tonight's outcome: a quiet standby note while the run passes, the
         alert a miss sends once it doesn't. Both fill one grid cell and only
         fade, so the cell takes the taller one's height at any width and the
         sandbox never changes height; a fixed min-height would miss wherever
         the text wraps differently. -->
    <div class="grid grid-cols-1">
      <div
        data-testid="standby"
        :aria-hidden="outcome === 'missed'"
        class="col-start-1 row-start-1 flex items-center justify-between rounded-lg border border-dashed border-[var(--border)] bg-[var(--surface-subtle)]/50 px-4 py-3 text-xs text-[var(--text-muted)] transition-opacity duration-200 motion-reduce:transition-none"
        :class="outcome === 'missed' ? 'pointer-events-none opacity-0' : 'opacity-100'"
      >
        <span class="flex items-center gap-2 font-mono">
          <span class="h-2 w-2 flex-shrink-0 rounded-full bg-[var(--status-up)]"></span>
          No alert fired · standing by for 03:00 UTC
        </span>
      </div>

      <!-- The same facts as the Telegram message in the alerts section below. -->
      <div
        data-testid="alert"
        :aria-hidden="outcome !== 'missed'"
        class="col-start-1 row-start-1 flex items-start gap-3.5 rounded-xl border border-[var(--border)] bg-[var(--surface)] px-4 py-3.5 shadow-[var(--shadow-card-hover)] transition-all duration-300 ease-out motion-reduce:transition-none"
        :class="
          outcome === 'missed'
            ? 'translate-y-0 opacity-100'
            : 'pointer-events-none translate-y-1.5 opacity-0'
        "
      >
        <img src="/favicon.svg" alt="" class="h-8 w-8 flex-shrink-0" />
        <div class="flex min-w-0 flex-1 flex-col gap-1">
          <div
            class="flex items-center justify-between gap-3 text-ui text-[var(--text-muted)]"
          >
            <span class="font-semibold text-[var(--text-strong)]">Checkmeup</span>
            <span class="flex items-center gap-2">
              <span
                class="rounded-full border border-[var(--border-strong)] px-2 py-px text-xs text-[var(--text)]"
                >via Telegram</span
              >
              <span class="font-mono">03:05</span>
            </span>
          </div>
          <div
            class="flex items-center gap-2 text-md font-semibold text-[var(--text-strong)]"
          >
            <span class="h-2 w-2 flex-shrink-0 rounded-full bg-[var(--status-down)]"></span>
            nightly-backup missed its ping
          </div>
          <div class="font-mono text-ui text-[var(--text)]">
            Expected at 03:05 UTC · missed by 18s
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
