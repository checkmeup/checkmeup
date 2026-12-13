<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import CheckStrip from '@/components/CheckStrip.vue'
import PingSimulator from '@/components/PingSimulator.vue'
import StatusLabel from '@/components/StatusLabel.vue'
import { monitorTypes, ownStatusSlug, ownStatusTitle } from '@/content/home'
import { liveStrip, stripTotals, type StatusSummary } from '@/lib/statusSummary'
import { statsLine } from '@/lib/platformStats'
import { usePlatformStats } from '@/composables/usePlatformStats'
import { normalizeUrl } from '@/lib/monitorIntent'
import { countFunnelStep } from '@/lib/funnel'

// The strip shows checkmeup.net's own status page, live. While it loads
// (and in the prerendered HTML, which has no backend) it's a skeleton of the
// same size, so nothing jumps and no made-up status flashes before the real
// one. Only if the request fails (like a local dev database without that
// page) does it fall back to the example job from the alert above:
// eighty-nine good nights, then tonight's miss.
const example = Array.from({ length: 90 }, (_, i) => ({ ok: i !== 89 }))
const skeleton = Array.from({ length: 90 }, () => ({ ok: null }))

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

// The hero's call to action (PRD onboarding): the URL typed goes on to
// sign-up, which starts the account with an uptime monitor on it.
const router = useRouter()
const url = ref('')
const urlError = ref('')

function startMonitoring() {
  const target = normalizeUrl(url.value)
  if (!target) {
    urlError.value = 'Type a website address, like yourclient.com.'
    return
  }
  urlError.value = ''
  countFunnelStep('hero-sign-up')
  void router.push({ path: '/sign-up', query: { monitor: 'uptime', target } })
}

function scrollToRow(id: string) {
  document.getElementById(id)?.scrollIntoView({ behavior: 'smooth' })
}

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
  <!-- The hero shows the product's one moment of value: a client's site, or a
       cron job, stops, and you hear about it first. The mesh is the one
       atmosphere Design System v4 allows: a faint wash, top right. -->
  <section class="border-b border-[var(--border)] bg-[image:var(--hero-mesh)] pt-14 pb-16 md:pt-20">
    <div class="mx-auto max-w-page px-4 sm:px-6">
      <!-- Top-aligned, so the sandbox growing or not never moves the copy. -->
      <div class="grid items-start gap-12 lg:grid-cols-[1fr_1.05fr] lg:gap-14">
        <div class="flex min-w-0 flex-col gap-6">
          <div class="flex flex-col gap-4">
            <!-- Each monitor type links to its card below. A click scrolls
                 there without putting the hash in the URL, so a reload starts
                 back at the top rather than at that card. -->
            <p
              class="self-start rounded-full border border-[var(--border)] bg-[var(--surface)] px-3 py-1 font-mono text-xs text-[var(--text-muted)]"
            >
              <template v-for="(m, i) in monitorTypes" :key="m.id"
                ><span v-if="i > 0" aria-hidden="true"> · </span
                ><a
                  :href="`#${m.id}`"
                  class="transition-colors hover:text-[var(--accent)]"
                  @click.prevent="scrollToRow(m.id)"
                  >{{ m.id }}</a
                ></template
              >
            </p>
            <h1
              class="text-display font-semibold text-[var(--text-strong)]"
            >
              Know before your client does.
            </h1>
          </div>
          <p class="max-w-[480px] text-lead text-[var(--text)]">
            Uptime, cron job, SSL and domain monitoring for the sites you look after. When one
            breaks, you hear about it on Telegram, Slack or email — before the person who pays you
            does.
          </p>
          <form
            class="flex max-w-[480px] flex-col gap-2.5"
            novalidate
            data-test="hero-url-form"
            @submit.prevent="startMonitoring"
          >
            <label for="hero-url" class="sr-only">Your website's address</label>
            <div class="flex flex-col gap-2 sm:flex-row">
              <Input
                id="hero-url"
                v-model="url"
                type="url"
                placeholder="yourclient.com"
                autocomplete="url"
                class="h-11 bg-[var(--surface)] text-base shadow-[var(--shadow-card)] aria-invalid:border-[var(--status-down)] sm:flex-1"
                :aria-invalid="urlError ? 'true' : undefined"
                aria-describedby="hero-url-note"
              />
              <Button type="submit" size="lg" class="px-6 text-md">Start monitoring</Button>
            </div>
            <p
              v-if="urlError"
              role="alert"
              class="text-ui text-[var(--status-down)]"
              data-test="hero-url-error"
            >
              {{ urlError }}
            </p>
            <p id="hero-url-note" class="text-ui text-[var(--text-dim)]">
              Free, no card ·
              <RouterLink to="/sign-up" class="text-[var(--accent)] hover:underline"
                >or monitor a cron job</RouterLink
              >
              ·
              <RouterLink to="/docs" class="text-[var(--accent)] hover:underline"
                >read the docs</RouterLink
              >
            </p>
          </form>
        </div>

        <PingSimulator />
      </div>

      <!-- checkmeup.net's own status: a skeleton while it loads, then live;
           the example job only if it can't load. Phones show the last 30
           days: 90 ticks in ~360px are hairlines. -->
      <div
        class="mt-14 flex flex-col gap-3 border-t border-[var(--border)] pt-6"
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
              <span class="font-semibold text-[var(--text-strong)]">nightly-backup</span>
              <span class="text-[var(--text-dim)]"> · Cron · example</span>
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
          <CheckStrip :checks="live.checks" :narrow-last="30" />
        </a>
        <CheckStrip v-else-if="failed" :checks="example" :narrow-last="30" />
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
          <span class="text-center max-sm:order-last max-sm:w-full max-sm:text-left">{{
            stats
          }}</span>
          <span>Today</span>
        </div>
      </div>
    </div>
  </section>
</template>
