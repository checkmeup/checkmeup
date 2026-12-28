<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import AddMonitorMenu from '@/components/AddMonitorMenu.vue'
import FirstMonitorForm from '@/components/FirstMonitorForm.vue'
import { type MonitorIntent, intentLabel } from '@/lib/monitorIntent'
import { createRouteName } from '@/lib/monitorRows'

// The two steps that stand in for an empty dashboard: a first monitor, then
// a status page to share with a client (ADR product: "give your clients a
// professional status page"). A free checker's hand-off makes the first step
// one click, to a form already filled in.
const props = defineProps<{
  hasMonitor: boolean
  intent: MonitorIntent | null
}>()

defineEmits<{ dismiss: [] }>()

const prefilledLink = computed(() =>
  props.intent
    ? { name: createRouteName[props.intent.type], query: { target: props.intent.target } }
    : null,
)
</script>

<template>
  <section
    aria-labelledby="onboarding-heading"
    class="flex flex-col gap-6 rounded-xl border border-[var(--border)] bg-[var(--surface-subtle)] p-5 sm:p-7"
  >
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div class="flex max-w-reading flex-col gap-2">
        <h1
          v-if="!hasMonitor"
          id="onboarding-heading"
          class="text-hero font-semibold text-[var(--text-strong)]"
        >
          Two steps to get set up.
        </h1>
        <h2
          v-else
          id="onboarding-heading"
          class="text-title font-semibold text-[var(--text-strong)]"
        >
          One step left: a status page for your client.
        </h2>
        <p class="text-base text-[var(--text-dim)]">
          Watch a site, a certificate, a domain or a job, then give your client a page that shows
          it's all fine.
        </p>
      </div>
      <button
        v-if="hasMonitor"
        type="button"
        class="text-sm text-[var(--text-dim)] hover:text-[var(--text)]"
        data-test="onboarding-dismiss"
        @click="$emit('dismiss')"
      >
        Hide
      </button>
    </div>

    <ol class="flex flex-col gap-4">
      <li class="flex flex-wrap items-center gap-4 border-t border-[var(--border)] pt-4" data-test="step-monitor">
        <span
          class="flex h-7 w-7 flex-shrink-0 items-center justify-center rounded-full text-sm font-semibold"
          :class="
            hasMonitor
              ? 'border border-[var(--status-up)] text-[var(--status-up)]'
              : 'bg-[var(--accent)] text-[var(--on-accent)]'
          "
          aria-hidden="true"
          >{{ hasMonitor ? '✓' : '1' }}</span
        >
        <div class="flex min-w-[220px] flex-1 flex-col gap-0.5">
          <p class="text-md font-medium text-[var(--text-strong)]">
            Add your first monitor<span v-if="hasMonitor" class="sr-only"> (done)</span>
          </p>
          <p class="text-sm text-[var(--text-dim)]">
            <template v-if="hasMonitor">Done. Checks run in the background from now on.</template>
            <template v-else-if="intent">{{ intentLabel(intent) }}: the form is filled in.</template>
            <template v-else>
              A cron job, a site, an SSL certificate, a domain, a port or a DNS record.
            </template>
          </p>
        </div>
        <div v-if="!hasMonitor && prefilledLink" class="flex flex-wrap items-center gap-3">
          <RouterLink
            :to="prefilledLink"
            class="rounded-lg bg-[var(--accent)] px-4 py-2.5 text-sm font-semibold text-[var(--on-accent)] transition-colors hover:bg-[var(--accent-hover)]"
            data-test="prefilled-monitor"
          >
            Monitor {{ intent!.target }}
          </RouterLink>
          <AddMonitorMenu />
        </div>
        <!-- Nothing handed off: a URL makes the first monitor in one step, as in the
             hero; a cron job, the other way in, stays one click away. -->
        <div v-else-if="!hasMonitor" class="flex w-full flex-col gap-3">
          <div class="flex flex-wrap items-start gap-3">
            <FirstMonitorForm />
            <AddMonitorMenu variant="secondary" />
          </div>
          <RouterLink
            :to="{ name: 'cron-monitor-create' }"
            class="text-ui text-[var(--accent)] underline-offset-4 hover:underline"
            data-test="first-monitor-cron"
            >Cron job? Get its ping URL →</RouterLink
          >
        </div>
      </li>

      <li class="flex flex-wrap items-center gap-4 border-t border-[var(--border)] pt-4" data-test="step-status-page">
        <span
          class="flex h-7 w-7 flex-shrink-0 items-center justify-center rounded-full text-sm font-semibold"
          :class="
            hasMonitor
              ? 'bg-[var(--accent)] text-[var(--on-accent)]'
              : 'border border-[var(--border-strong)] text-[var(--text-dim)]'
          "
          aria-hidden="true"
          >2</span
        >
        <div class="flex min-w-[220px] flex-1 flex-col gap-0.5">
          <p class="text-md font-medium text-[var(--text-strong)]">
            Give your client a status page
          </p>
          <p class="text-sm text-[var(--text-dim)]">
            A public page with your client's name and logo that shows their monitors are up. Send
            the link instead of answering "is the site down?"
          </p>
        </div>
        <RouterLink
          to="/status-pages/new"
          class="rounded-lg px-4 py-2.5 text-sm font-semibold transition-colors"
          :class="
            hasMonitor
              ? 'bg-[var(--accent)] text-[var(--on-accent)] hover:bg-[var(--accent-hover)]'
              : 'border border-[var(--border-strong)] text-[var(--text)] hover:bg-[var(--surface-raised)]'
          "
          data-test="create-status-page"
        >
          Create a status page
        </RouterLink>
      </li>
    </ol>
  </section>
</template>
