<script setup lang="ts">
import { nextTick, onMounted, onUnmounted, ref } from 'vue'
import { sampleEmail, sampleSlack, sampleSms, sampleTelegram, sampleWebhook } from '@/content/home'

// What a missed ping actually sends: the real message and payload
// (content/home.ts mirrors the worker's text), not a description. From lg
// every channel at once, three to a row: Telegram, Slack and email, then SMS
// beside the signed webhook. The webhook, the one dark code island, spans two
// columns but keeps to a few lines: its body as sent, one line of JSON, so it
// doesn't outweigh the messages people read. Narrower, a tab per channel,
// Telegram first: five stacked cards ran 1600px deep. Every panel stays in
// the HTML; a tab only hides the others below lg.
const channels = [
  { key: 'telegram', label: 'Telegram' },
  { key: 'slack', label: 'Slack' },
  { key: 'email', label: 'Email' },
  { key: 'sms', label: 'SMS' },
  { key: 'webhook', label: 'Webhook' },
] as const
type Channel = (typeof channels)[number]['key']
const active = ref<Channel>('telegram')

// Arrow keys move between the tabs, as a tablist's do.
const tabs = ref<HTMLButtonElement[]>([])
async function onTabKey(e: KeyboardEvent, i: number) {
  const step = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0
  if (!step) return
  e.preventDefault()
  const next = (i + step + channels.length) % channels.length
  const channel = channels.at(next)
  if (!channel) return
  active.value = channel.key
  await nextTick()
  tabs.value.at(next)?.focus()
}

// From lg every channel shows side by side and the tablist is hidden, so the
// panels drop their tabpanel role: a screen reader would announce tab panels
// with no tabs. Below lg, and in the prerender, they're tabs.
const wide = ref(false)
let wideQuery: MediaQueryList | undefined
function onWide(e: { matches: boolean }) {
  wide.value = e.matches
}
onMounted(() => {
  wideQuery = window.matchMedia('(min-width: 1024px)')
  onWide(wideQuery)
  wideQuery.addEventListener('change', onWide)
})
onUnmounted(() => wideQuery?.removeEventListener('change', onWide))

// Hidden below lg unless it's the chosen tab.
function panel(key: Channel) {
  return active.value === key ? '' : 'max-lg:hidden'
}

// The body as webhook.go's json.Marshal sends it: one line, no spaces.
const bodyEntries = Object.entries(sampleWebhook.body)
</script>

<template>
  <div class="flex min-w-0 flex-col gap-5">
    <div
      role="tablist"
      aria-label="Alert channel"
      class="-mx-4 flex gap-1 overflow-x-auto px-4 lg:hidden"
    >
      <button
        v-for="(c, i) in channels"
        :id="`channel-tab-${c.key}`"
        :key="c.key"
        ref="tabs"
        type="button"
        role="tab"
        :aria-selected="active === c.key"
        :aria-controls="`channel-${c.key}`"
        :tabindex="active === c.key ? 0 : -1"
        class="flex-shrink-0 rounded-full border px-3.5 py-2.5 font-mono text-xs whitespace-nowrap transition-colors hover:cursor-pointer"
        :class="
          active === c.key
            ? 'border-[var(--border-strong)] bg-[var(--surface)] text-[var(--text-strong)] shadow-[var(--shadow-card)]'
            : 'border-transparent text-[var(--text-muted)] hover:text-[var(--text)]'
        "
        @click="active = c.key"
        @keydown="onTabKey($event, i)"
      >
        {{ c.label }}
      </button>
    </div>

    <div class="grid min-w-0 grid-cols-1 items-stretch gap-5 lg:grid-cols-3">
      <!-- Telegram: drawn as the message itself, like the hero's alert. -->
      <div
        id="channel-telegram"
        :role="wide ? undefined : 'tabpanel'"
        :aria-labelledby="wide ? undefined : 'channel-tab-telegram'"
        class="flex min-w-0 flex-col gap-2"
        :class="panel('telegram')"
      >
        <h3 class="font-mono text-xs text-[var(--text-muted)] max-lg:sr-only">Telegram</h3>
        <div
          class="flex flex-1 items-start gap-3.5 rounded-xl border border-[var(--border)] bg-[var(--surface)] px-5 py-[18px] shadow-[var(--shadow-card)]"
        >
          <img src="/favicon.svg" alt="" class="h-9 w-9 flex-shrink-0" />
          <div class="flex min-w-0 flex-1 flex-col gap-2">
            <div class="flex justify-between gap-3 text-ui text-[var(--text-muted)]">
              <span class="font-semibold text-[var(--text-strong)]">Checkmeup</span>
              <span class="font-mono">{{ sampleTelegram.time }}</span>
            </div>
            <div class="flex items-center gap-2 text-md text-[var(--text-strong)]">
              <span class="h-2 w-2 flex-shrink-0 rounded-full bg-[var(--status-down)]"></span>
              <span
                ><strong class="font-semibold">{{ sampleTelegram.name }}</strong>
                {{ sampleTelegram.headline }}</span
              >
            </div>
            <dl class="flex flex-col gap-1 text-sm">
              <div v-for="d in sampleTelegram.details" :key="d.label" class="flex gap-1.5">
                <dt class="text-[var(--text-muted)]">{{ d.label }}:</dt>
                <dd
                  :class="
                    d.code
                      ? 'rounded-sm bg-[var(--surface-subtle)] px-1.5 font-mono text-ui text-[var(--text-strong)]'
                      : 'font-mono text-ui text-[var(--text)]'
                  "
                >
                  {{ d.value }}
                </dd>
              </div>
            </dl>
          </div>
        </div>
      </div>

      <!-- Slack: the header block and the fields section under it. -->
      <div
        id="channel-slack"
        :role="wide ? undefined : 'tabpanel'"
        :aria-labelledby="wide ? undefined : 'channel-tab-slack'"
        class="flex min-w-0 flex-col gap-2"
        :class="panel('slack')"
      >
        <h3 class="font-mono text-xs text-[var(--text-muted)] max-lg:sr-only">Slack</h3>
        <div
          class="flex flex-1 flex-col gap-2 rounded-xl border border-[var(--border)] bg-[var(--surface)] px-5 py-4 shadow-[var(--shadow-card)]"
        >
          <div
            class="flex items-center justify-between gap-3 text-ui text-[var(--text-muted)]"
          >
            <span class="font-semibold text-[var(--text-strong)]">Checkmeup</span>
            <span class="font-mono">{{ sampleTelegram.time }}</span>
          </div>
          <div class="text-lead font-semibold text-[var(--text-strong)]">
            {{ sampleSlack.header }}
          </div>
          <dl class="flex flex-col gap-0.5 text-sm">
            <div v-for="f in sampleSlack.fields" :key="f.label" class="flex gap-1.5">
              <dt class="font-semibold text-[var(--text-strong)]">{{ f.label }}:</dt>
              <dd class="text-[var(--text)]">{{ f.value }}</dd>
            </div>
          </dl>
        </div>
      </div>

      <!-- Email: the subject line, then the body. -->
      <div
        id="channel-email"
        :role="wide ? undefined : 'tabpanel'"
        :aria-labelledby="wide ? undefined : 'channel-tab-email'"
        class="flex min-w-0 flex-col gap-2"
        :class="panel('email')"
      >
        <h3 class="font-mono text-xs text-[var(--text-muted)] max-lg:sr-only">Email</h3>
        <div
          class="flex flex-1 flex-col rounded-xl border border-[var(--border)] bg-[var(--surface)] shadow-[var(--shadow-card)]"
        >
          <div
            class="flex flex-col gap-0.5 border-b border-[var(--border)] px-5 py-3 text-ui"
          >
            <span class="text-[var(--text-muted)]">From Checkmeup · {{ sampleTelegram.time }}</span>
            <span class="font-semibold text-[var(--text-strong)]">{{ sampleEmail.subject }}</span>
          </div>
          <div class="flex flex-col gap-2 px-5 py-4 text-sm text-[var(--text)]">
            <p class="text-[var(--text-strong)]">{{ sampleEmail.headline }}</p>
            <p class="font-mono text-ui">
              <template v-for="(line, i) in sampleEmail.details" :key="line"
                ><br v-if="i > 0" />{{ line }}</template
              >
            </p>
          </div>
        </div>
      </div>

      <!-- SMS: the one text, as a phone shows it. Only paid plans carry SMS
           credits, one a send (ADR billing), so the card says both. -->
      <div
        id="channel-sms"
        :role="wide ? undefined : 'tabpanel'"
        :aria-labelledby="wide ? undefined : 'channel-tab-sms'"
        data-testid="sms"
        class="flex min-w-0 flex-col gap-2"
        :class="panel('sms')"
      >
        <div class="flex items-baseline justify-between gap-3 max-lg:justify-end">
          <h3 class="font-mono text-xs text-[var(--text-muted)] max-lg:sr-only">SMS</h3>
          <span
            class="-my-1 rounded-full border border-[var(--border-strong)] px-2 py-px text-xs text-[var(--text)]"
            >Paid plans</span
          >
        </div>
        <div
          class="flex flex-1 flex-col gap-2 rounded-xl border border-[var(--border)] bg-[var(--surface)] px-5 py-4 shadow-[var(--shadow-card)]"
        >
          <div class="flex justify-between gap-3 text-ui text-[var(--text-muted)]">
            <span class="font-semibold text-[var(--text-strong)]">Checkmeup</span>
            <span class="font-mono">{{ sampleTelegram.time }}</span>
          </div>
          <p
            class="self-start rounded-2xl rounded-tl-sm bg-[var(--surface-subtle)] px-3.5 py-2.5 text-sm leading-[1.5] text-[var(--text-strong)]"
          >
            {{ sampleSms }}
          </p>
          <p class="mt-auto pt-1 text-xs text-[var(--text-muted)]">One SMS credit per alert</p>
        </div>
      </div>

      <!-- Webhook: the request as sent, two columns wide from lg: the
           request line and headers, then the body on one line, as it goes
           out. How it's signed rides in the label. -->
      <div
        id="channel-webhook"
        :role="wide ? undefined : 'tabpanel'"
        :aria-labelledby="wide ? undefined : 'channel-tab-webhook'"
        class="flex min-w-0 flex-col gap-2 lg:col-span-2"
        :class="panel('webhook')"
      >
        <div class="flex items-baseline justify-between gap-3 max-lg:justify-end">
          <h3 class="font-mono text-xs text-[var(--text-muted)] max-lg:sr-only">Signed webhook</h3>
          <span class="font-mono text-xs text-[var(--text-muted)]">HMAC-SHA256 of the body</span>
        </div>
        <div
          class="flex flex-1 flex-col gap-3 rounded-xl border border-[var(--border)] bg-[var(--surface)] px-5 py-4 font-mono text-ui leading-[1.7] text-[var(--text)] shadow-[var(--shadow-card)]"
        >
          <pre
            class="font-mono whitespace-pre-wrap [overflow-wrap:anywhere]"
          ><span class="font-semibold text-[var(--text-strong)]">{{ sampleWebhook.requestLine }}</span>
<template v-for="(h, i) in sampleWebhook.headers" :key="h.name"><span class="text-[var(--text-muted)]">{{ h.name }}:</span> {{ h.value }}<template v-if="i < sampleWebhook.headers.length - 1">
</template></template></pre>
          <pre
            data-testid="webhook-body"
            class="border-t border-[var(--border)] pt-3 font-mono whitespace-pre-wrap [overflow-wrap:anywhere]"
          >{<template v-for="([key, value], i) in bodyEntries" :key="key"><span class="text-[var(--accent)]">"{{ key }}"</span>:"{{ value }}"{{ i < bodyEntries.length - 1 ? ',' : '' }}</template>}</pre>
        </div>
      </div>
    </div>
  </div>
</template>
