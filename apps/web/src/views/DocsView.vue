<script setup lang="ts">
import LandingLayout from '@/layouts/LandingLayout.vue'
import DocsGettingStarted from '@/components/docs/DocsGettingStarted.vue'
import DocsCron from '@/components/docs/DocsCron.vue'
import DocsUptime from '@/components/docs/DocsUptime.vue'
import DocsSsl from '@/components/docs/DocsSsl.vue'
import DocsDomain from '@/components/docs/DocsDomain.vue'
import DocsPort from '@/components/docs/DocsPort.vue'
import DocsDns from '@/components/docs/DocsDns.vue'
import DocsProjects from '@/components/docs/DocsProjects.vue'
import DocsTelegram from '@/components/docs/DocsTelegram.vue'
import DocsEmail from '@/components/docs/DocsEmail.vue'
import DocsWebhook from '@/components/docs/DocsWebhook.vue'
import DocsSlack from '@/components/docs/DocsSlack.vue'
import DocsSms from '@/components/docs/DocsSms.vue'
import DocsStatusPages from '@/components/docs/DocsStatusPages.vue'
import DocsIncidents from '@/components/docs/DocsIncidents.vue'
import DocsMaintenance from '@/components/docs/DocsMaintenance.vue'
import DocsAppearance from '@/components/docs/DocsAppearance.vue'
import DocsPlans from '@/components/docs/DocsPlans.vue'
import DocsApi from '@/components/docs/DocsApi.vue'
import DocsMcp from '@/components/docs/DocsMcp.vue'
import DocsHelp from '@/components/docs/DocsHelp.vue'
import { useSeo } from '@/composables/useSeo'

useSeo({
  title: 'Docs: Set Up Monitors, Alerts and the API — Checkmeup',
  description:
    'How to set up cron, uptime, SSL, domain, port, and DNS monitors, alerts, status pages, and the public API on Checkmeup.',
  path: '/docs',
})

const sections = [
  { id: 'getting-started', label: 'Getting started' },
  { id: 'cron', label: 'Cron job monitoring' },
  { id: 'uptime', label: 'Uptime monitoring' },
  { id: 'ssl', label: 'SSL expiry monitoring' },
  { id: 'domain', label: 'Domain expiry monitoring' },
  { id: 'port', label: 'Port (TCP) monitoring' },
  { id: 'dns', label: 'DNS record monitoring' },
  { id: 'projects', label: 'Projects' },
  { id: 'telegram', label: 'Telegram alerts' },
  { id: 'email', label: 'Email alerts' },
  { id: 'webhook', label: 'Webhook alerts' },
  { id: 'slack', label: 'Slack alerts' },
  { id: 'sms', label: 'SMS alerts' },
  { id: 'status-pages', label: 'Status pages' },
  { id: 'incidents', label: 'Incident management' },
  { id: 'maintenance', label: 'Maintenance windows' },
  { id: 'appearance', label: 'Appearance' },
  { id: 'plans', label: 'Plans & limits' },
  { id: 'api', label: 'Public API' },
  { id: 'mcp', label: 'MCP server' },
  { id: 'help', label: 'Need help?' },
]
</script>

<template>
  <LandingLayout>
    <!-- Hero -->
    <section class="mx-auto max-w-[1200px] px-4 pt-16 pb-10 sm:px-6 sm:pt-24 sm:pb-12">
      <h1
        class="mb-4 text-[44px] leading-[1.02] font-semibold tracking-[-0.045em] text-[var(--text-strong)] sm:text-[60px]"
      >
        Documentation
      </h1>
      <p class="text-lg max-w-2xl text-[var(--text-dim)]">
        Everything Checkmeup does today, in plain language — how to set up a monitor, what triggers
        an alert, and what each plan actually includes.
      </p>
    </section>

    <div class="mx-auto flex max-w-[1200px] flex-col gap-12 px-4 pb-24 sm:px-6 lg:flex-row">
      <!-- Sidebar nav -->
      <nav class="lg:w-56 flex-shrink-0">
        <div
          class="lg:sticky lg:top-24 flex lg:flex-col gap-1 overflow-x-auto pb-2 lg:pb-0 -mx-1 px-1"
        >
          <a
            v-for="s in sections"
            :key="s.id"
            :href="`#${s.id}`"
            class="whitespace-nowrap rounded-lg px-3 py-2 text-sm text-[var(--text-dim)] transition-colors hover:bg-[var(--surface-raised)] hover:text-[var(--text)]"
          >
            {{ s.label }}
          </a>
        </div>
      </nav>

      <!-- Content -->
      <div class="flex-1 min-w-0 space-y-16">
        <DocsGettingStarted />

        <DocsCron />

        <DocsUptime />

        <DocsSsl />

        <DocsDomain />

        <DocsPort />

        <DocsDns />

        <DocsProjects />

        <DocsTelegram />

        <DocsEmail />

        <DocsWebhook />

        <DocsSlack />

        <DocsSms />

        <DocsStatusPages />

        <DocsIncidents />

        <DocsMaintenance />

        <DocsAppearance />

        <DocsPlans />

        <DocsApi />

        <DocsMcp />

        <DocsHelp />
      </div>
    </div>
  </LandingLayout>
</template>
