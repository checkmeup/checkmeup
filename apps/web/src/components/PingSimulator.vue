<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { ToggleGroupItem, ToggleGroupRoot } from 'radix-vue'
import CheckStrip from '@/components/CheckStrip.vue'

// The hero's sandbox: one monitor and what happens when the thing it watches
// stops. A tab picks the story. A website comes first, since the URL field
// beside it starts one; a cron job second, for the curl line. An example, not
// live data: checkmeup.net's own live strip sits in the status pages section.
//
// The server and the prerendered page render the check still running, the
// alert's text in the HTML but hidden, so the browser never shows the alert
// and then takes it back: that blinked as the page came alive.
type Scenario = 'site' | 'cron'
type Outcome = 'waiting' | 'ok' | 'down'

// Each story's text. The alerts mirror the backend's: buildUptimeDownAlert
// and buildOverdueAlert in apps/api/internal/worker. A failing uptime check
// is checked again 30 seconds later before it counts (ADR alerting).
const SCENARIOS = {
  site: {
    tab: 'Website',
    groupLabel: 'Example: a website and its downtime alert',
    terminalTitle: 'acme-shop.com · uptime',
    comment: '# GET https://acme-shop.com',
    // Five minutes apart, as Hobby checks, the plan a sign-up starts on.
    lines: ['14:22:00  200 OK · 142ms', '14:27:00  200 OK · 138ms'],
    waiting: '14:32:00  checking...',
    up: '✓ 14:32:00  200 OK · 151ms · up',
    down: '✗ 14:32:00  HTTP 503, again at 14:32:30 · down',
    okLabel: '200 OK',
    downLabel: 'HTTP 503',
    today: 'Today',
    dayOk: 'up all day',
    todayWaiting: 'checking now',
    todayDown: 'down since 14:32',
    todayUp: 'up, 151ms',
    standby: 'No alert fired · checking every 5 minutes',
    alertTitle: 'acme-shop.com is down',
    alertDetail: 'HTTP 503 · https://acme-shop.com',
    alertTime: '14:32',
  },
  cron: {
    tab: 'Cron job',
    groupLabel: 'Example: a cron job and its missed-ping alert',
    terminalTitle: 'crontab -e · server-01',
    comment: '# nightly database backup',
    lines: [],
    waiting: '03:00:00 UTC · waiting for ping...',
    up: '✓ 03:00:04 ping received · up',
    down: '✗ 03:05:00 no ping in the 5 min grace · down',
    okLabel: 'Ping OK 03:00:04',
    downLabel: 'No ping',
    today: 'Tonight',
    dayOk: 'pinged at 03:00:0',
    todayWaiting: 'waiting for ping',
    todayDown: 'no ping by 03:05',
    todayUp: 'pinged at 03:00:04',
    standby: 'No alert fired · standing by for 03:00 UTC',
    alertTitle: 'nightly-backup missed its ping',
    alertDetail: 'Due at 03:00 UTC · no ping by the end of its 5 min grace',
    alertTime: '03:05',
  },
} as const

const scenario = ref<Scenario>('site')
const outcome = ref<Outcome>('waiting')
const s = computed(() => SCENARIOS[scenario.value])

// The check plays out once, when at least half the sandbox first comes into
// view: the check runs, then the failure lands. Below the fold, as on phones,
// it waits for the visitor to get there. Reduced motion, or a browser without
// IntersectionObserver, shows the failure at once.
const REPLAY_DELAY_MS = 1200
const root = ref<HTMLElement | null>(null)
let replayTimer: ReturnType<typeof setTimeout> | undefined
let observer: IntersectionObserver | undefined

function fail() {
  outcome.value = 'down'
}

function stopReplay() {
  observer?.disconnect()
  clearTimeout(replayTimer)
}

onMounted(() => {
  const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  if (reduced || typeof IntersectionObserver === 'undefined' || !root.value) {
    fail()
    return
  }
  observer = new IntersectionObserver(
    (entries) => {
      if (!entries.some((e) => e.isIntersecting)) return
      observer?.disconnect()
      replayTimer = setTimeout(fail, REPLAY_DELAY_MS)
    },
    { threshold: 0.5 },
  )
  observer.observe(root.value)
})

// Single-choice groups always keep one pressed: clicking the pressed item
// again would otherwise clear it. A choice stops the replay for good; a new
// story opens on its failure, the point of it.
function chooseScenario(value: string | string[] | undefined) {
  if (value !== 'site' && value !== 'cron') return
  stopReplay()
  scenario.value = value
  outcome.value = 'down'
}

function chooseOutcome(value: string | string[] | undefined) {
  if (value !== 'ok' && value !== 'down') return
  stopReplay()
  outcome.value = value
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
  stopReplay()
  clearTimeout(copiedTimer)
})

function dayName(daysAgo: number) {
  if (daysAgo === 0) return s.value.today
  if (daysAgo === 1) return 'Yesterday'
  return `${daysAgo} days ago`
}

// Ninety days, the oldest first; every earlier one passed, so only today
// changes. A cron day names the second its ping came in.
const checks = computed(() =>
  Array.from({ length: 90 }, (_, i) => {
    const daysAgo = 89 - i
    const day = dayName(daysAgo)
    if (daysAgo === 0) {
      if (outcome.value === 'waiting') return { ok: null, label: `${day} · ${s.value.todayWaiting}` }
      if (outcome.value === 'down') return { ok: false, label: `${day} · ${s.value.todayDown}` }
      return { ok: true, label: `${day} · ${s.value.todayUp}` }
    }
    const ok = scenario.value === 'cron' ? `${s.value.dayOk}${2 + (i % 6)}` : s.value.dayOk
    return { ok: true, label: `${day} · ${ok}` }
  }),
)

const segment =
  'min-h-10 rounded-md px-2.5 py-1.5 text-xs transition-colors sm:min-h-0 hover:cursor-pointer hover:text-[var(--text)] data-[state=on]:bg-[var(--surface)] data-[state=on]:shadow-[var(--shadow-card)]'
</script>

<template>
  <div
    ref="root"
    role="group"
    :aria-label="s.groupLabel"
    class="flex min-w-0 flex-col gap-4 rounded-xl border border-[var(--border)] bg-[var(--surface)] p-4 shadow-[var(--shadow-card)] sm:p-5"
  >
    <!-- The story, then the outcome to try. -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <ToggleGroupRoot
        type="single"
        :model-value="scenario"
        aria-label="What to monitor"
        class="inline-flex rounded-lg border border-[var(--border)] bg-[var(--surface-subtle)] p-0.5"
        @update:model-value="chooseScenario"
      >
        <ToggleGroupItem
          v-for="(value, key) in SCENARIOS"
          :key="key"
          :value="key"
          :class="segment"
          class="font-semibold text-[var(--text-muted)] data-[state=on]:text-[var(--text-strong)]"
        >
          {{ value.tab }}
        </ToggleGroupItem>
      </ToggleGroupRoot>
      <div class="flex items-center gap-2">
        <span class="text-xs text-[var(--text-muted)]">Try it:</span>
        <ToggleGroupRoot
          type="single"
          :model-value="outcome"
          :aria-label="scenario === 'site' ? 'The next check' : 'Tonight\'s run'"
          class="inline-flex rounded-lg border border-[var(--border)] bg-[var(--surface-subtle)] p-0.5"
          @update:model-value="chooseOutcome"
        >
          <ToggleGroupItem
            value="ok"
            :class="segment"
            class="font-mono text-[var(--text-muted)] data-[state=on]:text-[var(--text-strong)]"
          >
            {{ s.okLabel }}
          </ToggleGroupItem>
          <ToggleGroupItem
            value="down"
            :class="segment"
            class="font-mono text-[var(--text-muted)] data-[state=on]:text-[var(--status-down)]"
          >
            {{ s.downLabel }}
          </ToggleGroupItem>
        </ToggleGroupRoot>
      </div>
    </div>

    <!-- The monitor's log. The cron story's crontab line: from sm up the type
         scales with the terminal's own width (cqi), so the 64-character line
         fits on one line: Geist Mono is 0.6em a character, so it needs
         38.4em, and 2.3cqi keeps that under the content width. The size sits
         on a child: cqi on the container itself would measure the next
         container up, here none, so the viewport. -->
    <div
      class="@container overflow-hidden rounded-lg bg-[var(--terminal-bg)] font-mono text-ui leading-[1.75] text-[var(--terminal-text)]"
    >
      <div
        class="flex min-h-8 items-center justify-between gap-3 bg-[var(--terminal-header)] px-4 py-1.5 text-xs text-[var(--terminal-dim)]"
      >
        <span>{{ s.terminalTitle }}</span>
        <span v-if="scenario === 'site'">every 5 min</span>
        <button
          v-else
          type="button"
          aria-label="Copy the crontab line"
          class="rounded-sm px-2 py-0.5 text-[var(--terminal-text)] transition-colors hover:cursor-pointer hover:bg-[rgb(255_255_255/8%)]"
          @click="copyCronLine"
        >
          {{ copied ? 'Copied' : 'Copy' }}
        </button>
      </div>
      <div class="px-4 py-3 sm:text-[length:clamp(10px,2.3cqi,13px)]">
        <div class="text-[var(--terminal-dim)]">{{ s.comment }}</div>
        <!-- One crontab line. Only on phones, where it can't fit, it wraps
             like a terminal would, at a space, with a hanging indent; curl
             and its flags stay together. A backslash would be wrong here:
             crontab has no line continuation. -->
        <div
          v-if="scenario === 'cron'"
          class="max-sm:pl-[2ch] max-sm:-indent-[2ch] sm:whitespace-nowrap"
        >
          0 3 * * * /opt/backup.sh
          <span class="text-[var(--terminal-accent)]"
            >&amp;&amp; <span class="whitespace-nowrap">curl -fsS</span>
            checkmeup.net/ping/k7f2c9</span
          >
        </div>
        <div v-for="line in s.lines" :key="line" class="whitespace-pre">{{ line }}</div>
        <div
          v-if="scenario === 'cron'"
          class="mt-2 border-t border-[rgb(255_255_255/10%)] pt-2 text-[var(--terminal-dim)]"
        >
          $ tail checkmeup/pings
        </div>
        <!-- The check playing out, under a rule as the cron story's pings
             are, so from sm up both stories are one height and switching
             never moves the page below; on phones the crontab line wraps. -->
        <div
          data-testid="ping-status"
          class="whitespace-pre-wrap"
          :class="[
            outcome === 'down' ? 'text-[var(--terminal-down)]' : 'text-[var(--terminal-accent)]',
            scenario === 'site' ? 'mt-2 border-t border-[rgb(255_255_255/10%)] pt-2' : '',
          ]"
        >
          <span v-if="outcome === 'waiting'" class="inline-flex items-center gap-2">
            <span
              class="h-1.5 w-1.5 flex-shrink-0 animate-pulse rounded-full bg-[var(--terminal-accent)] motion-reduce:animate-none"
            ></span>
            {{ s.waiting }}
          </span>
          <template v-else-if="outcome === 'ok'">{{ s.up }}</template>
          <template v-else>{{ s.down }}</template>
        </div>
      </div>
    </div>

    <div class="flex flex-col gap-1.5">
      <CheckStrip :checks="checks" :narrow-last="30" unit="days" />
      <div class="flex justify-between text-xs text-[var(--text-muted)]">
        <span><span class="sm:hidden">30</span><span class="max-sm:hidden">90</span> days ago</span>
        <span>{{ s.today }}</span>
      </div>
    </div>

    <!-- The outcome: a quiet standby note while the check passes, the alert
         a failure sends once it doesn't. Both fill one grid cell and only
         fade, so the cell takes the taller one's height at any width and the
         sandbox never changes height; a fixed min-height would miss wherever
         the text wraps differently. -->
    <div class="grid grid-cols-1">
      <div
        data-testid="standby"
        :aria-hidden="outcome === 'down'"
        class="col-start-1 row-start-1 flex items-center justify-between rounded-lg border border-dashed border-[var(--border)] bg-[var(--surface-subtle)]/50 px-4 py-3 text-xs text-[var(--text-muted)] transition-opacity duration-200 motion-reduce:transition-none"
        :class="outcome === 'down' ? 'pointer-events-none opacity-0' : 'opacity-100'"
      >
        <span class="flex items-center gap-2 font-mono">
          <span class="h-2 w-2 flex-shrink-0 rounded-full bg-[var(--status-up)]"></span>
          {{ s.standby }}
        </span>
      </div>

      <!-- The same facts as the Telegram message in the alerts section below. -->
      <div
        data-testid="alert"
        :aria-hidden="outcome !== 'down'"
        class="col-start-1 row-start-1 flex items-start gap-3.5 rounded-xl border border-[var(--border)] bg-[var(--surface)] px-4 py-3.5 shadow-[var(--shadow-card-hover)] transition-all duration-300 ease-out motion-reduce:transition-none"
        :class="
          outcome === 'down'
            ? 'translate-y-0 opacity-100'
            : 'pointer-events-none translate-y-1.5 opacity-0'
        "
      >
        <img src="/favicon.svg" alt="" class="h-8 w-8 flex-shrink-0" />
        <div class="flex min-w-0 flex-1 flex-col gap-1">
          <div class="flex items-center justify-between gap-3 text-ui text-[var(--text-muted)]">
            <span class="font-semibold text-[var(--text-strong)]">Checkmeup</span>
            <span class="flex items-center gap-2">
              <span
                class="rounded-full border border-[var(--border-strong)] px-2 py-px text-xs text-[var(--text)]"
                >via Telegram</span
              >
              <span class="font-mono">{{ s.alertTime }}</span>
            </span>
          </div>
          <div class="flex items-center gap-2 text-md font-semibold text-[var(--text-strong)]">
            <span class="h-2 w-2 flex-shrink-0 rounded-full bg-[var(--status-down)]"></span>
            {{ s.alertTitle }}
          </div>
          <!-- Wrapped only between its facts, not at a URL's hyphen. -->
          <div class="font-mono text-ui text-[var(--text)]">
            <template v-for="(part, i) in s.alertDetail.split(' · ')" :key="part"
              ><template v-if="i > 0"> · </template
              ><span class="whitespace-nowrap">{{ part }}</span></template
            >
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
