<script setup lang="ts">
import { ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import PingSimulator from '@/components/PingSimulator.vue'
import { monitorTypes } from '@/content/home'
import { normalizeUrl } from '@/lib/monitorIntent'
import { countFunnelStep } from '@/lib/funnel'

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
                  class="-my-2 inline-block py-2 transition-colors hover:text-[var(--accent)]"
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
                @input="urlError = ''"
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
              Free for 10 monitors, no card.
            </p>
          </form>
          <!-- The other way in, for a job rather than a site: its own line,
               not small print beside the price. -->
          <RouterLink
            to="/sign-up"
            class="-mt-2 self-start text-sm font-semibold text-[var(--accent)] hover:underline"
            >Cron job? Get its ping URL →</RouterLink
          >
        </div>

        <PingSimulator />
      </div>
    </div>
  </section>
</template>
