<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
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
import PageHero from '@/components/PageHero.vue'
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

// The section being read, marked in the sidebar: the last one whose heading
// has reached the band under the sticky header (where a sidebar link scrolls
// it, scroll-mt-24), or the last section once the page can't scroll further.
// Browser-only, so it starts on mount (prerender safety, design.md §6).
const HEADER_BAND = 120
const active = ref(sections[0].id)
const nav = ref<HTMLElement>()
let frame = 0

function findActive() {
  frame = 0
  const doc = document.documentElement
  if (window.innerHeight + window.scrollY >= doc.scrollHeight - 2) {
    active.value = sections[sections.length - 1].id
    return
  }
  let id = sections[0].id
  for (const s of sections) {
    const el = document.getElementById(s.id)
    if (!el || el.getBoundingClientRect().top > HEADER_BAND) break
    id = s.id
  }
  active.value = id
}

function onScroll() {
  if (!frame) frame = requestAnimationFrame(findActive)
}

// Keep the marked link in view inside the sidebar, which scrolls on its own:
// down the column on a wide screen, across the strip on a phone.
watch(active, (id) => {
  const box = nav.value
  const link = box?.querySelector<HTMLElement>(`a[href="#${id}"]`)
  if (!box || !link) return
  if (link.offsetTop < box.scrollTop) box.scrollTop = link.offsetTop
  else if (link.offsetTop + link.offsetHeight > box.scrollTop + box.clientHeight)
    box.scrollTop = link.offsetTop + link.offsetHeight - box.clientHeight
  if (link.offsetLeft < box.scrollLeft) box.scrollLeft = link.offsetLeft
  else if (link.offsetLeft + link.offsetWidth > box.scrollLeft + box.clientWidth)
    box.scrollLeft = link.offsetLeft + link.offsetWidth - box.clientWidth
})

onMounted(() => {
  findActive()
  window.addEventListener('scroll', onScroll, { passive: true })
})

onBeforeUnmount(() => {
  window.removeEventListener('scroll', onScroll)
  cancelAnimationFrame(frame)
})
</script>

<template>
  <LandingLayout>
    <PageHero title="Documentation">
      Everything Checkmeup does today, in plain language — how to set up a monitor, what triggers
      an alert, and what each plan actually includes.
    </PageHero>

    <div class="mx-auto flex max-w-page flex-col gap-12 px-4 pb-24 sm:px-6 lg:flex-row">
      <!-- Sidebar nav -->
      <nav class="lg:w-56 flex-shrink-0">
        <div
          ref="nav"
          class="relative lg:sticky lg:top-24 flex lg:flex-col gap-1 overflow-x-auto pb-2 lg:pb-0 -mx-1 px-1 lg:max-h-[calc(100dvh-7rem)] lg:overflow-y-auto"
        >
          <a
            v-for="s in sections"
            :key="s.id"
            :href="`#${s.id}`"
            :aria-current="active === s.id ? 'location' : undefined"
            class="whitespace-nowrap rounded-md px-3 py-2 text-sm font-medium transition-colors"
            :class="
              active === s.id
                ? 'bg-[var(--surface-raised)] text-[var(--text-strong)]'
                : 'text-[var(--text-dim)] hover:bg-[var(--surface-raised)] hover:text-[var(--text)]'
            "
          >
            {{ s.label }}
          </a>
        </div>
      </nav>

      <!-- Content -->
      <div class="min-w-0 max-w-reading flex-1 space-y-16">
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
