<script setup lang="ts">
import { TabsContent, TabsList, TabsRoot, TabsTrigger } from 'radix-vue'
import { sampleEmail, sampleSlack, sampleTelegram, sampleWebhook } from '@/content/home'

// What a missed ping actually sends, a tab per channel: the real message and
// payload (content/home.ts mirrors the worker's text), not a description.
const tabs = [
  { value: 'telegram', label: 'Telegram' },
  { value: 'webhook', label: 'Signed Webhook' },
  { value: 'slack', label: 'Slack' },
  { value: 'email', label: 'Email' },
]

const lastBodyKey = Object.keys(sampleWebhook.body).at(-1)
</script>

<template>
  <TabsRoot default-value="telegram" class="flex min-w-0 flex-col gap-4">
    <TabsList
      aria-label="Alert channel"
      class="inline-flex self-start overflow-x-auto rounded-lg border border-[var(--border)] bg-[var(--surface-subtle)] p-0.5 max-sm:max-w-full"
    >
      <TabsTrigger
        v-for="t in tabs"
        :key="t.value"
        :value="t.value"
        class="rounded-md px-3 py-1.5 text-[13px] whitespace-nowrap text-[var(--text-muted)] transition-colors hover:cursor-pointer hover:text-[var(--text)] data-[state=active]:bg-[var(--surface)] data-[state=active]:font-medium data-[state=active]:text-[var(--text-strong)] data-[state=active]:shadow-[var(--shadow-card)]"
        >{{ t.label }}</TabsTrigger
      >
    </TabsList>

    <!-- Telegram: drawn as the message itself, like the hero's alert. -->
    <TabsContent value="telegram" class="max-w-[560px]">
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
    </TabsContent>

    <!-- Webhook: the request as sent, on a dark code island. -->
    <TabsContent value="webhook" class="flex min-w-0 flex-col gap-2">
      <p class="font-mono text-xs text-[var(--text-muted)]">
        Signed with HMAC-SHA256 of the body
      </p>
      <pre
        class="rounded-xl bg-[var(--terminal-bg)] px-5 py-4 font-mono text-[12.5px] leading-[1.7] whitespace-pre-wrap text-[var(--terminal-text)] [overflow-wrap:anywhere]"
      ><span class="font-semibold">{{ sampleWebhook.requestLine }}</span>
<template v-for="h in sampleWebhook.headers" :key="h.name"><span class="text-[var(--terminal-dim)]">{{ h.name }}:</span> {{ h.value }}
</template>
{<template v-for="(value, key) in sampleWebhook.body" :key="key">
  <span class="text-[var(--terminal-accent)]">"{{ key }}"</span>: "{{ value }}"{{ key === lastBodyKey ? '' : ',' }}</template>
}</pre>
    </TabsContent>

    <!-- Slack: the header block and the fields section under it. -->
    <TabsContent value="slack" class="max-w-[560px]">
      <div
        class="flex flex-col gap-2 rounded-xl border border-[var(--border)] bg-[var(--surface)] px-5 py-4 shadow-[var(--shadow-card)]"
      >
        <div class="flex items-center justify-between gap-3 text-[13px] text-[var(--text-muted)]">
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
    </TabsContent>

    <!-- Email: the subject line, then the body. -->
    <TabsContent value="email" class="max-w-[560px]">
      <div
        class="flex flex-col rounded-xl border border-[var(--border)] bg-[var(--surface)] shadow-[var(--shadow-card)]"
      >
        <div class="flex flex-col gap-0.5 border-b border-[var(--border)] px-5 py-3 text-[13px]">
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
    </TabsContent>
  </TabsRoot>
</template>
