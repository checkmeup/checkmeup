<script setup lang="ts">
import { monitorTypes } from '@/content/home'

// The six monitor types as a 3×2 bento (Design System v4): each card a
// miniature of what that monitor shows, then what it watches, how often it
// looks and when it alerts. The previews are drawings of example data, not
// live checks. `id` is the anchor the hero's eyebrow scrolls to.

// The uptime sparkline: response times in ms, oldest first, drawn into a
// 120×32 box.
const latencies = [168, 151, 160, 144, 139, 152, 147, 136, 158, 141, 149, 142]
const sparkline = latencies
  .map((ms, i) => {
    const x = (i / (latencies.length - 1)) * 120
    const y = 30 - ((ms - 130) / 45) * 28
    return `${x.toFixed(1)},${y.toFixed(1)}`
  })
  .join(' ')
</script>

<template>
  <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
    <article
      v-for="m in monitorTypes"
      :id="m.id"
      :key="m.id"
      class="flex scroll-mt-24 flex-col gap-4 rounded-xl border border-[var(--border)] bg-[var(--surface)] p-5 shadow-[var(--shadow-card)] transition-shadow hover:shadow-[var(--shadow-card-hover)]"
    >
      <h3 class="text-[15px] font-semibold text-[var(--text-strong)]">{{ m.name }}</h3>

      <!-- The preview: the same height on every card, so the text below
           lines up across a row. -->
      <div
        aria-hidden="true"
        class="flex h-[104px] flex-col justify-center rounded-lg border border-[var(--border)] bg-[var(--surface-subtle)] px-3.5 font-mono text-xs"
      >
        <!-- Cron: tonight's schedule, the ping inside its grace period. -->
        <template v-if="m.id === 'cron'">
          <div class="mb-2.5 flex justify-between text-[var(--text-muted)]">
            <span class="text-[var(--text-strong)]">0 3 * * *</span>
            <span>grace 5 min</span>
          </div>
          <div class="relative h-2 rounded-full bg-[var(--border)]">
            <div
              class="absolute inset-y-0 left-1/3 w-1/6 rounded-full bg-[var(--color-green-300)]/50"
            ></div>
            <div
              class="absolute top-1/2 left-[34%] h-3.5 w-3.5 -translate-y-1/2 rounded-full border-2 border-[var(--surface)] bg-[var(--status-up)]"
            ></div>
          </div>
          <!-- 02:50 to 03:20: 03:00 sits at a third, 03:05 at half. -->
          <div class="relative mt-2 h-4 text-[11px] text-[var(--text-muted)]">
            <span class="absolute left-0">02:50</span>
            <span class="absolute left-1/3 -translate-x-1/2">03:00</span>
            <span class="absolute left-1/2 -translate-x-1/4">03:05</span>
            <span class="absolute right-0">03:20</span>
          </div>
        </template>

        <!-- Uptime: response times, the last one and its status. -->
        <template v-else-if="m.id === 'uptime'">
          <div class="mb-2 flex items-center justify-between">
            <span class="text-[var(--text-strong)]">142ms</span>
            <span
              class="rounded-full bg-[var(--accent-wash)] px-2 py-0.5 text-[11px] text-[var(--status-up)]"
              >200 OK</span
            >
          </div>
          <svg viewBox="0 0 120 32" preserveAspectRatio="none" class="h-9 w-full">
            <polyline
              :points="sparkline"
              fill="none"
              stroke="var(--accent)"
              stroke-width="1.5"
              vector-effect="non-scaling-stroke"
              stroke-linejoin="round"
            />
          </svg>
        </template>

        <!-- SSL expiry: how much of the certificate's life is left. -->
        <template v-else-if="m.id === 'ssl'">
          <div class="mb-2.5 flex justify-between text-[var(--text-muted)]">
            <span class="text-[var(--text-strong)]">acme-shop.com:443</span>
            <span class="text-[var(--status-degraded)]">14 days left</span>
          </div>
          <div class="h-2 overflow-hidden rounded-full bg-[var(--border)]">
            <div class="ml-auto h-full w-[16%] rounded-full bg-[var(--status-degraded)]"></div>
          </div>
          <div class="mt-2 flex justify-between text-[11px] text-[var(--text-muted)]">
            <span>issued</span><span>warns at 14 · 7 · 3</span>
          </div>
        </template>

        <!-- Domain expiry: the registration as RDAP or WHOIS reports it. -->
        <template v-else-if="m.id === 'domain'">
          <div class="flex items-center justify-between">
            <span class="text-[var(--text-strong)]">client-site.com</span>
            <span class="text-[11px] text-[var(--text-muted)]">RDAP</span>
          </div>
          <div class="mt-1.5 text-base font-semibold text-[var(--text-strong)] tabular-nums">
            Expires in 30d
          </div>
          <div class="mt-1.5 flex gap-1.5 text-[11px]">
            <span
              class="rounded-full bg-[var(--status-down-wash)] px-2 py-0.5 text-[var(--status-down)]"
              >30d sent</span
            >
            <span class="rounded-full border border-[var(--border)] px-2 py-0.5 text-[var(--text-muted)]"
              >14d</span
            >
            <span class="rounded-full border border-[var(--border)] px-2 py-0.5 text-[var(--text-muted)]"
              >7d</span
            >
          </div>
        </template>

        <!-- Port (TCP): the connect log. -->
        <template v-else-if="m.id === 'port'">
          <div
            class="-mx-3.5 flex h-[104px] flex-col justify-center gap-0.5 rounded-lg bg-[var(--terminal-bg)] px-3.5 text-[11.5px] text-[var(--terminal-text)]"
          >
            <div class="text-[var(--terminal-dim)]">tcp://db.internal:5432 -> OPEN (5ms)</div>
            <div class="text-[var(--terminal-dim)]">tcp://db.internal:5432 -> OPEN (3ms)</div>
            <div>
              tcp://db.internal:5432 -> <span class="text-[var(--terminal-accent)]">OPEN (4ms)</span>
            </div>
          </div>
        </template>

        <!-- DNS record: the change it alerts on. -->
        <template v-else-if="m.id === 'dns'">
          <div class="mb-1.5 text-[var(--text-muted)]">
            <span class="text-[var(--text-strong)]">A</span> acme-shop.com
          </div>
          <div class="rounded bg-[var(--status-down-wash)] px-2 py-0.5 text-[var(--status-down)]">
            - 203.0.113.10
          </div>
          <div class="mt-1 rounded bg-[var(--accent-wash)] px-2 py-0.5 text-[var(--status-up)]">
            + 198.51.100.7
          </div>
        </template>
      </div>

      <dl class="flex flex-col gap-2.5 text-sm leading-[1.5]">
        <div>
          <dt class="text-xs text-[var(--text-muted)]">Watches</dt>
          <dd class="text-[var(--text)]">{{ m.watches }}</dd>
        </div>
        <div>
          <dt class="text-xs text-[var(--text-muted)]">How often</dt>
          <dd>
            <span class="font-mono text-[13px] text-[var(--text-strong)]">{{ m.often }}</span>
            <span v-if="m.oftenNote" class="ml-2 text-xs text-[var(--text-muted)]">{{
              m.oftenNote
            }}</span>
          </dd>
        </div>
        <div>
          <dt class="text-xs text-[var(--text-muted)]">Alerts you when</dt>
          <dd class="text-[var(--text)]">{{ m.alerts }}</dd>
        </div>
      </dl>
    </article>
  </div>
</template>
