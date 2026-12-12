<script setup lang="ts">
import { sampleEmail, sampleSlack, sampleSms, sampleTelegram, sampleWebhook } from '@/content/home'

// What a missed ping actually sends, every channel side by side: the real
// message and payload (content/home.ts mirrors the worker's text), not a
// description. Three columns, each filled to the row's height: Telegram over
// Slack, Email over SMS, and the webhook, the tallest, alone. Only from lg:
// at md a third of the width breaks the schedule and the monitor's name.
const lastBodyKey = Object.keys(sampleWebhook.body).at(-1)
</script>

<template>
  <div class="grid min-w-0 grid-cols-1 items-stretch gap-5 lg:grid-cols-3">
    <div class="flex min-w-0 flex-col gap-5">
      <!-- Telegram: drawn as the message itself, like the hero's alert. -->
      <div class="flex flex-col gap-2">
        <h3 class="font-mono text-xs text-[var(--text-muted)]">Telegram</h3>
        <div
          class="flex items-start gap-3.5 rounded-xl border border-[var(--border)] bg-[var(--surface)] px-5 py-[18px] shadow-[var(--shadow-card)]"
        >
          <img src="/favicon.svg" alt="" class="h-9 w-9 flex-shrink-0" />
          <div class="flex min-w-0 flex-1 flex-col gap-2">
            <div class="flex justify-between gap-3 text-[13px] text-[var(--text-muted)]">
              <span class="font-semibold text-[var(--text-strong)]">Checkmeup</span>
              <span class="font-mono">{{ sampleTelegram.time }}</span>
            </div>
            <div class="flex items-center gap-2 text-[15px] text-[var(--text-strong)]">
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
                      ? 'rounded bg-[var(--surface-subtle)] px-1.5 font-mono text-[13px] text-[var(--text-strong)]'
                      : 'font-mono text-[13px] text-[var(--text)]'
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
      <div class="flex flex-1 flex-col gap-2">
        <h3 class="font-mono text-xs text-[var(--text-muted)]">Slack</h3>
        <div
          class="flex flex-1 flex-col gap-2 rounded-xl border border-[var(--border)] bg-[var(--surface)] px-5 py-4 shadow-[var(--shadow-card)]"
        >
          <div
            class="flex items-center justify-between gap-3 text-[13px] text-[var(--text-muted)]"
          >
            <span class="font-semibold text-[var(--text-strong)]">Checkmeup</span>
            <span class="font-mono">{{ sampleTelegram.time }}</span>
          </div>
          <div class="text-[17px] font-semibold text-[var(--text-strong)]">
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
    </div>

    <div class="flex min-w-0 flex-col gap-5">
      <!-- Email: the subject line, then the body. -->
      <div class="flex flex-col gap-2">
        <h3 class="font-mono text-xs text-[var(--text-muted)]">Email</h3>
        <div
          class="flex flex-col rounded-xl border border-[var(--border)] bg-[var(--surface)] shadow-[var(--shadow-card)]"
        >
          <div
            class="flex flex-col gap-0.5 border-b border-[var(--border)] px-5 py-3 text-[13px]"
          >
            <span class="text-[var(--text-muted)]">From Checkmeup · {{ sampleTelegram.time }}</span>
            <span class="font-semibold text-[var(--text-strong)]">{{ sampleEmail.subject }}</span>
          </div>
          <div class="flex flex-col gap-2 px-5 py-4 text-sm text-[var(--text)]">
            <p class="text-[var(--text-strong)]">{{ sampleEmail.headline }}</p>
            <p class="font-mono text-[13px] leading-relaxed">
              <template v-for="(line, i) in sampleEmail.details" :key="line"
                ><br v-if="i > 0" />{{ line }}</template
              >
            </p>
          </div>
        </div>
      </div>

      <!-- SMS: the one text, as a phone shows it. Only paid plans carry SMS
           credits (ADR billing), so the card says so. -->
      <div data-testid="sms" class="flex flex-1 flex-col gap-2">
        <div class="flex items-baseline justify-between gap-3">
          <h3 class="font-mono text-xs text-[var(--text-muted)]">SMS</h3>
          <span
            class="rounded-full border border-[var(--border-strong)] px-2 py-px text-xs text-[var(--text)]"
            >Paid plans</span
          >
        </div>
        <div
          class="flex flex-1 flex-col gap-2 rounded-xl border border-[var(--border)] bg-[var(--surface)] px-5 py-4 shadow-[var(--shadow-card)]"
        >
          <div class="flex justify-between gap-3 text-[13px] text-[var(--text-muted)]">
            <span class="font-semibold text-[var(--text-strong)]">Checkmeup</span>
            <span class="font-mono">{{ sampleTelegram.time }}</span>
          </div>
          <p
            class="self-start rounded-2xl rounded-tl-sm bg-[var(--surface-subtle)] px-3.5 py-2.5 text-sm leading-[1.5] text-[var(--text-strong)]"
          >
            {{ sampleSms }}
          </p>
        </div>
      </div>
    </div>

    <!-- Webhook: the request as sent, on a dark code island the full height
         of the row, with how it's signed at its foot. -->
    <div class="flex min-w-0 flex-col gap-2">
      <h3 class="font-mono text-xs text-[var(--text-muted)]">Signed Webhook</h3>
      <div
        class="flex h-full flex-col justify-between gap-4 rounded-xl bg-[var(--terminal-bg)] px-5 py-4 font-mono text-[12.5px] leading-[1.7] text-[var(--terminal-text)]"
      >
        <pre
          class="font-mono whitespace-pre-wrap [overflow-wrap:anywhere]"
        ><span class="font-semibold">{{ sampleWebhook.requestLine }}</span>
<template v-for="h in sampleWebhook.headers" :key="h.name"><span class="text-[var(--terminal-dim)]">{{ h.name }}:</span> {{ h.value }}
</template>
{<template v-for="(value, key) in sampleWebhook.body" :key="key">
  <span class="text-[var(--terminal-accent)]">"{{ key }}"</span>: "{{ value }}"{{ key === lastBodyKey ? '' : ',' }}</template>
}</pre>
        <p
          class="border-t border-[rgb(255_255_255/10%)] pt-3 text-xs text-[var(--terminal-dim)]"
        >
          # X-Checkmeup-Signature: HMAC-SHA256 of the body
        </p>
      </div>
    </div>
  </div>
</template>
