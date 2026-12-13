<script setup lang="ts">
import { RouterLink } from 'vue-router'
import UrlStartForm from '@/components/UrlStartForm.vue'
import PingSimulator from '@/components/PingSimulator.vue'
import { monitorTypes } from '@/content/home'

function scrollToTypes() {
  document.getElementById('monitor-types')?.scrollIntoView({ behavior: 'smooth' })
}
</script>

<template>
  <!-- The hero shows the product's one moment of value: a client's site, or a
       cron job, stops, and you hear about it first. The mesh is the one
       atmosphere Design System v4 allows: a faint wash, top right. -->
  <section class="bg-[image:var(--hero-mesh)] pt-14 pb-12 md:pt-20 md:pb-14">
    <div class="mx-auto max-w-page px-4 sm:px-6">
      <!-- Top-aligned, so the sandbox growing or not never moves the copy. -->
      <div class="grid items-start gap-12 lg:grid-cols-[1fr_1.05fr] lg:gap-14">
        <div class="flex min-w-0 flex-col gap-6">
          <div class="flex flex-col gap-4">
            <!-- What the lead doesn't say: how many types, and the free
                 plan's size. It links to the monitor types below; a click
                 scrolls there without putting the hash in the URL, so a
                 reload starts back at the top. -->
            <a
              href="#monitor-types"
              data-testid="hero-eyebrow"
              class="hit-area self-start rounded-full border border-[var(--border)] bg-[var(--surface)] px-3 py-1 text-xs text-[var(--text-muted)] transition-colors hover:text-[var(--accent)]"
              @click.prevent="scrollToTypes"
              >{{ monitorTypes.length }} monitor types · free for 10 →</a
            >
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
          <UrlStartForm input-id="hero-url" step="hero-sign-up" note="Free for 10 monitors, no card." />
          <!-- The other way in, for a job rather than a site: its own line,
               not small print beside the price. -->
          <RouterLink
            to="/sign-up"
            class="-mt-2 self-start text-sm font-semibold text-[var(--accent)] hover:underline hit-area"
            >Cron job? Get its ping URL →</RouterLink
          >
        </div>

        <PingSimulator />
      </div>
    </div>
  </section>
</template>
