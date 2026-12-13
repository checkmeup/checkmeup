<script setup lang="ts">
import { useHead } from '@unhead/vue'
import LandingLayout from '@/layouts/LandingLayout.vue'
import CtaBanner from '@/components/CtaBanner.vue'
import PlanSlider from '@/components/PlanSlider.vue'
import HeroSection from '@/components/HeroSection.vue'
import CheckStrip from '@/components/CheckStrip.vue'
import MonitorBento from '@/components/MonitorBento.vue'
import AlertChannels from '@/components/AlertChannels.vue'
import OwnStatusStrip from '@/components/OwnStatusStrip.vue'
import McpSession from '@/components/McpSession.vue'
import { useSeo } from '@/composables/useSeo'
import {
  statusRows,
  statusPageFeatures,
  plans,
  everyPlan,
  ownStatusSlug,
  vsUptimeRobot,
  mcpPoints,
} from '@/content/home'

// The live badge of checkmeup.net's own status page, shown as one of the
// things a client sees; its embed snippet lives in the app, on a status page's
// own page, where whoever set the page up copies it.
const statusUrl = `https://checkmeup.net/status/${ownStatusSlug}`
const badgeUrl = `${statusUrl}/badge.svg`

// A 40-tick strip for the status page mockup, red on the row's outage days.
function ticksFor(down: number[]) {
  return Array.from({ length: 40 }, (_, i) => ({ ok: !down.includes(i) }))
}

useSeo({
  title: 'Checkmeup — monitoring for freelancers & client sites',
  description:
    'Cron, uptime, SSL, domain, port and DNS monitors with alerts and branded status pages — built for freelancers and agencies managing client sites.',
  path: '/',
})

// Organization + SoftwareApplication structured data, so search results can
// show Checkmeup's identity (logo, GitHub) and pricing directly rather than
// just a title/description — same idea as the FAQPage/Article schema already
// on the FAQ and blog-post pages. Offers are derived from the real `plans`
// data so this can't silently drift from actual pricing.
const organizationSchema = {
  '@context': 'https://schema.org',
  '@type': 'Organization',
  name: 'Checkmeup',
  url: 'https://checkmeup.net',
  logo: 'https://checkmeup.net/img/checkmeup-og.png',
  sameAs: ['https://github.com/checkmeup/checkmeup'],
}

const softwareApplicationSchema = {
  '@context': 'https://schema.org',
  '@type': 'SoftwareApplication',
  name: 'Checkmeup',
  applicationCategory: 'BusinessApplication',
  operatingSystem: 'Web',
  url: 'https://checkmeup.net',
  description:
    'Cron, uptime, SSL, domain expiry, port (TCP), and DNS record monitors with execution logs, Telegram alerts, and branded status pages — built for freelancers and agencies managing client sites.',
  offers: plans.map((plan) => ({
    '@type': 'Offer',
    name: plan.name,
    price: plan.price,
    priceCurrency: 'USD',
  })),
}

useHead({
  script: [
    { type: 'application/ld+json', innerHTML: JSON.stringify(organizationSchema) },
    { type: 'application/ld+json', innerHTML: JSON.stringify(softwareApplicationSchema) },
  ],
})
</script>

<template>
  <LandingLayout>
    <!-- The structure (Design System v4): every section runs the full width,
         its content in one column, set apart by space, not hairlines. The
         order follows the hero's outage (ADR product): what it sends, what
         the client sees, then every monitor type, pricing and who runs it. -->
    <HeroSection />

    <!-- What an outage actually sends: the real message and payload,
         not a description of them, every channel side by side under a
         heading that runs the column's width, as over the monitor types. -->
    <section class="py-12 sm:py-14">
      <div class="mx-auto max-w-page px-4 sm:px-6">
        <!-- The docs link stands apart, semibold, as pricing's beside its heading. -->
        <div class="mb-10 flex flex-wrap items-end justify-between gap-4">
          <div class="flex max-w-reading flex-col gap-3">
            <h2
              class="text-page font-semibold text-[var(--text-strong)]"
            >
              What you get when a client's site goes down.
            </h2>
            <p class="text-lead text-[var(--text)]">
              The acme-shop.com outage from the top of the page, as each channel shows it.
            </p>
          </div>
          <RouterLink
            to="/docs"
            class="text-sm font-semibold text-[var(--accent)] hover:underline hit-area"
          >
            How each channel works →
          </RouterLink>
        </div>
        <AlertChannels />
      </div>
    </section>

    <!-- Status pages highlight -->
    <section class="py-12 sm:py-14">
      <div class="mx-auto max-w-page px-4 sm:px-6">
        <div class="grid items-center gap-12 lg:grid-cols-[1fr_1.1fr] lg:gap-14">
          <div class="flex min-w-0 flex-col gap-5">
            <h2
              class="text-page font-semibold text-[var(--text-strong)]"
            >
              Give your clients a page they can bookmark.
            </h2>
            <p class="text-lead text-[var(--text)]">
              Create a branded status page for every client site. They see uptime, incidents, and
              maintenance windows — you stay in control, and it looks like your work.
            </p>
            <!-- What the client gets, each item real (ADR status-pages); the
                 badge shows itself, linked to checkmeup.net's own page. -->
            <ul class="flex flex-col gap-2.5 text-md text-[var(--text)]" data-testid="status-features">
              <li v-for="f in statusPageFeatures" :key="f" class="flex items-start gap-2.5">
                <svg
                  class="mt-1 h-4 w-4 flex-shrink-0 text-[var(--accent)]"
                  viewBox="0 0 16 16"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="2"
                  aria-hidden="true"
                >
                  <path d="M3 8.5l3 3 7-7" stroke-linecap="round" stroke-linejoin="round" />
                </svg>
                <span>{{ f }}</span>
              </li>
              <li class="flex flex-wrap items-center gap-x-2.5 gap-y-1.5">
                <svg
                  class="h-4 w-4 flex-shrink-0 text-[var(--accent)]"
                  viewBox="0 0 16 16"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="2"
                  aria-hidden="true"
                >
                  <path d="M3 8.5l3 3 7-7" stroke-linecap="round" stroke-linejoin="round" />
                </svg>
                <span>A live badge for the client's footer, like ours:</span>
                <a :href="statusUrl" class="inline-flex max-sm:ml-6.5">
                  <img :src="badgeUrl" alt="checkmeup.net status" height="20" />
                </a>
              </li>
            </ul>
            <RouterLink
              to="/sign-up"
              class="self-start rounded-lg bg-[var(--accent)] px-5 py-2.5 text-sm font-semibold text-[var(--on-accent)] shadow-[var(--shadow-card)] transition-colors hover:bg-[var(--accent-hover)]"
            >
              Create a status page →
            </RouterLink>
          </div>

          <!-- Status page mockup: mirrors the real public page's layout, with
               the kind of client brand and monitors a freelancer would show. -->
          <div
            class="flex flex-col gap-6 rounded-xl border border-[var(--border)] bg-[var(--surface)] p-6 shadow-[var(--shadow-card)] sm:p-8"
          >
            <span class="text-lead font-semibold text-[var(--text-strong)]"
              >Acme Shop <span class="font-normal text-[var(--text-muted)]">status</span></span
            >
            <div class="flex items-center gap-3">
              <span
                class="h-3 w-3 rounded-full bg-[var(--status-up)] ring-4 ring-[var(--accent-wash)]"
              ></span>
              <span class="text-title font-semibold text-[var(--text-strong)]"
                >All systems operational</span
              >
            </div>
            <div class="flex flex-col">
              <div
                v-for="row in statusRows"
                :key="row.name"
                class="flex flex-col gap-2.5 border-t border-[var(--border)] py-4"
              >
                <div class="flex items-baseline justify-between gap-3">
                  <span class="font-mono text-sm font-medium text-[var(--text-strong)]">{{
                    row.name
                  }}</span>
                  <span class="inline-flex items-center gap-3 text-ui text-[var(--text)]">
                    <span
                      data-testid="mockup-uptime"
                      class="font-mono text-[var(--text-muted)] tabular-nums"
                      >{{ row.pct }}</span
                    >
                    <span class="inline-flex items-center gap-2">
                      <span class="h-2 w-2 rounded-full bg-[var(--status-up)]"></span>
                      Operational
                    </span>
                  </span>
                </div>
                <CheckStrip size="sm" unit="days" :checks="ticksFor(row.down)" />
                <!-- The red day's incident, as the page lists it once resolved. -->
                <p
                  v-if="row.incident"
                  class="flex items-center gap-2 text-ui text-[var(--text-dim)]"
                  data-testid="mockup-incident"
                >
                  <span
                    class="rounded-full bg-[var(--accent-wash)] px-2 py-px text-xs font-medium text-[var(--accent)]"
                    >Resolved</span
                  >
                  {{ row.incident }}
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Monitor types: a card each, with a miniature of what it shows. The
         hero's eyebrow scrolls here. -->
    <section id="monitor-types" class="scroll-mt-16 py-12 sm:py-14">
      <div class="mx-auto max-w-page px-4 sm:px-6">
        <div class="mb-10 max-w-reading">
          <h2
            class="mb-3 text-page font-semibold text-[var(--text-strong)]"
          >
            Six monitor types, one dashboard.
          </h2>
          <p class="text-lead text-[var(--text)]">
            What each one watches, how often it looks, and when it wakes you up. Group them by
            client: a project holds one client's site, certificate, domain and cron jobs, and every
            alert from it starts with the client's name, [Acme Shop].
          </p>
        </div>

        <MonitorBento />
      </div>
    </section>

    <!-- From the editor: the MCP server, after the monitor types it creates.
         The session shows the workflow, the copy what it takes and what it
         won't do; the setup is in the docs. -->
    <section class="py-12 sm:py-14">
      <div class="mx-auto max-w-page px-4 sm:px-6">
        <div class="grid items-center gap-12 lg:grid-cols-[1fr_1.1fr] lg:gap-14">
          <div class="flex min-w-0 flex-col gap-5">
            <h2 class="text-page font-semibold text-[var(--text-strong)]">
              Add the monitor while you write the job.
            </h2>
            <p class="text-lead text-[var(--text)]">
              Checkmeup has an MCP server. Ask the assistant in your editor to watch the cron job you
              just wrote, and it creates the monitor and puts the ping in the script.
            </p>
            <ul class="flex flex-col gap-2.5 text-md text-[var(--text)]" data-testid="mcp-points">
              <li v-for="point in mcpPoints" :key="point" class="flex items-start gap-2.5">
                <svg
                  class="mt-1 h-4 w-4 flex-shrink-0 text-[var(--accent)]"
                  viewBox="0 0 16 16"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="2"
                  aria-hidden="true"
                >
                  <path d="M3 8.5l3 3 7-7" stroke-linecap="round" stroke-linejoin="round" />
                </svg>
                <span>{{ point }}</span>
              </li>
            </ul>
            <RouterLink
              to="/docs#mcp"
              class="text-sm font-semibold text-[var(--accent)] hover:underline hit-area self-start"
            >
              How to connect it →
            </RouterLink>
          </div>
          <McpSession />
        </div>
      </div>
    </section>

    <!-- Pricing: one table of what differs between plans; what doesn't is
         one line under it. The slider tints the plan that fits. -->
    <section class="py-12 sm:py-14">
      <div class="mx-auto max-w-page px-4 sm:px-6">
        <div class="mb-10 flex flex-wrap items-end justify-between gap-4">
          <div class="flex max-w-reading flex-col gap-3">
            <h2
              class="text-page font-semibold text-[var(--text-strong)]"
            >
              Pay for monitors, not seats.
            </h2>
            <p class="text-lead text-[var(--text)]">
              Hobby is free: 10 monitors, 5-minute checks and a status page, no card. Paid plans, from
              $9 a month, take you to 30–1,000 monitors with 1-minute checks, more status pages
              without our branding, and SMS alerts.
            </p>
          </div>
          <RouterLink
            to="/pricing"
            class="text-sm font-semibold text-[var(--accent)] hover:underline hit-area"
          >
            See full pricing details →
          </RouterLink>
        </div>

        <PlanSlider />
        <p class="mt-4 text-ui text-[var(--text-muted)]">
          {{ everyPlan }} Paying yearly gets two months free.
        </p>

        <!-- The comparison every freelancer makes: UptimeRobot's free plan
             has more monitors, so say what ours has that theirs doesn't. -->
        <div
          data-testid="vs-uptimerobot"
          class="mt-10 grid items-center gap-5 rounded-xl border border-[var(--border)] bg-[var(--surface)] p-6 shadow-[var(--shadow-card)] lg:grid-cols-[200px_minmax(0,1fr)_auto] lg:gap-8"
        >
          <h3 class="text-md font-semibold text-[var(--text-strong)]">Coming from UptimeRobot?</h3>
          <ul class="grid gap-3 text-sm text-[var(--text)] sm:grid-cols-3 sm:gap-6">
            <li v-for="r in vsUptimeRobot" :key="r" class="flex items-start gap-2.5">
              <svg
                class="mt-0.5 h-4 w-4 flex-shrink-0 text-[var(--accent)]"
                viewBox="0 0 16 16"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                aria-hidden="true"
              >
                <path d="M3 8.5l3 3 7-7" stroke-linecap="round" stroke-linejoin="round" />
              </svg>
              <span>{{ r }}</span>
            </li>
          </ul>
          <RouterLink
            to="/alternatives/uptimerobot"
            class="text-sm font-semibold whitespace-nowrap text-[var(--accent)] hover:underline hit-area"
          >
            Full comparison →
          </RouterLink>
        </div>
      </div>
    </section>

    <!-- Who runs it: a monitoring tool asks for trust, and a named person
         with a track record earns more of it than another feature list.
         An editorial card, its key facts beside it, each said once: the
         story holds what the column doesn't. Across the card's foot,
         checkmeup.net's own live strip: the one server, watched in the open. -->
    <section class="pt-12 pb-16 sm:pt-14 sm:pb-20">
      <div class="mx-auto max-w-page px-4 sm:px-6">
        <!-- From lg two columns: the story beside its key facts and links, so
             the card has no empty right third; stacked on phones. -->
        <article
          class="grid gap-8 rounded-xl border border-[var(--border)] bg-[var(--surface)] p-6 shadow-[var(--shadow-card)] sm:p-10 lg:grid-cols-[minmax(0,1fr)_240px] lg:gap-12"
        >
          <div class="flex flex-col gap-6 sm:flex-row sm:items-start sm:gap-10">
            <img
              src="/img/andrew.jpg"
              alt="Andrew Molyuk"
              width="80"
              height="80"
              loading="lazy"
              class="h-20 w-20 flex-shrink-0 rounded-xl border border-[var(--border)] object-cover"
            />
            <div class="flex min-w-0 flex-col gap-4">
              <h2
                class="text-page font-semibold text-[var(--text-strong)]"
              >
                Run by an engineer who has kept systems up since 1991.
              </h2>
              <p class="text-lead text-[var(--text)]">
                I'm Andrew Molyuk. Checkmeup is the simple, reliable tool I wanted for my own cron
                jobs and sites. A failed check runs again 30 seconds later before it alerts you, so
                a network blip doesn't wake you at night.
              </p>
              <p class="text-lead text-[var(--text)]">
                The code is public on GitHub, with every architecture decision written down next
                to it. If something breaks, you'll hear it from me.
              </p>
            </div>
          </div>

          <aside
            aria-label="Key facts"
            class="flex flex-col gap-5 border-t border-[var(--border)] pt-6 text-sm lg:border-t-0 lg:border-l lg:pt-0 lg:pl-12"
          >
            <dl class="flex flex-col gap-4">
              <div>
                <dt class="text-xs text-[var(--text-muted)]">8 years CTO of Vidcrunch</dt>
                <dd class="font-semibold text-[var(--text-strong)]">About 23B events a day</dd>
              </div>
              <div>
                <dt class="text-xs text-[var(--text-muted)]">If Checkmeup shuts down</dt>
                <dd class="font-semibold text-[var(--text-strong)]">90 days' notice</dd>
              </div>
              <div>
                <dt class="text-xs text-[var(--text-muted)]">The code</dt>
                <dd class="font-semibold text-[var(--text-strong)]">Licensed for self-hosting</dd>
              </div>
            </dl>
            <div class="flex flex-col gap-2 font-semibold">
              <RouterLink to="/about" class="text-[var(--accent)] hover:underline hit-area"
                >More about me →</RouterLink
              >
              <a
                href="https://github.com/checkmeup/checkmeup"
                target="_blank"
                rel="noopener noreferrer"
                class="text-[var(--accent)] hover:underline hit-area"
                >Source on GitHub →</a
              >
            </div>
          </aside>

          <div class="border-t border-[var(--border)] pt-6 lg:col-span-2">
            <OwnStatusStrip />
          </div>
        </article>
      </div>
    </section>

    <CtaBanner
      title="Know before your client does."
      subtitle="Paste a client's URL and we start checking it the moment you sign up."
      url-form
    />
  </LandingLayout>
</template>
