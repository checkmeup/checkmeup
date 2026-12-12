<script setup lang="ts">
import { computed, ref } from 'vue'
import { useHead } from '@unhead/vue'
import LandingLayout from '@/layouts/LandingLayout.vue'
import CtaBanner from '@/components/CtaBanner.vue'
import PlanSlider from '@/components/PlanSlider.vue'
import HeroSection from '@/components/HeroSection.vue'
import CheckStrip from '@/components/CheckStrip.vue'
import MonitorBento from '@/components/MonitorBento.vue'
import AlertChannels from '@/components/AlertChannels.vue'
import { useSeo } from '@/composables/useSeo'
import { checksLine } from '@/lib/platformStats'
import { usePlatformStats } from '@/composables/usePlatformStats'
import { statusRows, plans, everyPlan, ownStatusSlug, useCases } from '@/content/home'

// The live badge of checkmeup.net's own status page, and the snippet that
// embeds it, in whichever format the visitor picks.
const statusUrl = `https://checkmeup.net/status/${ownStatusSlug}`
const badgeUrl = `${statusUrl}/badge.svg`
const badgeFormat = ref<'markdown' | 'html'>('markdown')
const badgeSnippet = computed(() =>
  badgeFormat.value === 'markdown'
    ? `[![status](${badgeUrl})](${statusUrl})`
    : `<a href="${statusUrl}"><img src="${badgeUrl}" alt="status"></a>`,
)
const copied = ref(false)
let copiedTimer: ReturnType<typeof setTimeout> | undefined

function copyBadgeSnippet() {
  navigator.clipboard.writeText(badgeSnippet.value)
  copied.value = true
  clearTimeout(copiedTimer)
  copiedTimer = setTimeout(() => {
    copied.value = false
  }, 1500)
}

// The founder card's counter of the checks Checkmeup ran, once they load and
// only when there are enough to show (lib/platformStats.ts). The hero reads
// the same query, so the page asks once.
const { data: platformStats } = usePlatformStats()
const checks = computed(() => (platformStats.value ? checksLine(platformStats.value) : null))

// A 40-tick strip for the status page mockup: as many failed ticks as the
// row's uptime percentage leaves, spread through the run.
function ticksFor(pct: string) {
  const failures = Math.round(((100 - parseFloat(pct)) / 100) * 40)
  const every = failures > 0 ? Math.floor(40 / (failures + 1)) : 0
  return Array.from({ length: 40 }, (_, i) => ({
    ok: !(failures > 0 && i > 0 && i % every === 0 && i / every <= failures),
  }))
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
    'Cron, uptime, SSL, domain expiry, port (TCP), and DNS record monitors with execution logs, Telegram alerts, and branded status pages — built for freelancers and solo devs managing client sites.',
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
         divided from the next by a hairline, its content in one 1140px
         column. No vertical rails, so the page breathes. -->
    <HeroSection />

    <!-- Monitor types: a card each, with a miniature of what it shows. -->
    <section class="border-b border-[var(--border)] py-16 sm:py-20">
      <div class="mx-auto max-w-[1140px] px-5 sm:px-10">
        <div class="mb-10 max-w-[640px]">
          <h2
            class="mb-3 text-[length:clamp(1.75rem,3vw,2.25rem)] leading-[1.15] font-semibold tracking-[-0.025em] text-[var(--text-strong)]"
          >
            Six monitor types, one dashboard.
          </h2>
          <p class="text-base leading-[1.6] text-[var(--text)]">
            What each one watches, how often it looks, and when it wakes you up.
          </p>
        </div>

        <MonitorBento />

        <p
          data-testid="free-tools"
          class="mt-6 rounded-lg border border-[var(--border)] bg-[var(--surface)] px-4 py-3 text-sm text-[var(--text)]"
        >
          Test a client domain right now, no signup required:
          <RouterLink to="/tools/ssl-checker" class="text-[var(--accent)] hover:underline"
            >SSL certificate checker</RouterLink
          >
          ·
          <RouterLink to="/tools/domain-expiry-checker" class="text-[var(--accent)] hover:underline"
            >Domain expiry checker</RouterLink
          >
          ·
          <RouterLink to="/tools/dns-lookup" class="text-[var(--accent)] hover:underline"
            >DNS lookup</RouterLink
          >.
        </p>
      </div>
    </section>

    <!-- What a missed ping actually sends: the real message and payload,
         not a description of them, every channel side by side under a
         heading that runs the column's width, as over the monitor types. -->
    <section class="border-b border-[var(--border)] py-16 sm:py-20">
      <div class="mx-auto max-w-[1140px] px-5 sm:px-10">
        <div class="mb-10 max-w-[640px]">
          <h2
            class="mb-3 text-[length:clamp(1.75rem,3vw,2.25rem)] leading-[1.15] font-semibold tracking-[-0.025em] text-[var(--text-strong)]"
          >
            What the 03:00 backup's alert looks like.
          </h2>
          <p class="text-base leading-[1.6] text-[var(--text)]">
            The same miss, as it reaches each channel.
            <RouterLink to="/docs" class="text-[var(--accent)] hover:underline"
              >How each channel works →</RouterLink
            >
          </p>
        </div>
        <AlertChannels />
      </div>
    </section>

    <!-- Status pages highlight -->
    <section class="border-b border-[var(--border)] py-16 sm:py-20">
      <div
        class="mx-auto max-w-[1140px] px-5 sm:px-10 grid items-center gap-12 lg:grid-cols-[1fr_1.1fr] lg:gap-14"
      >
        <div class="flex min-w-0 flex-col gap-5">
          <p class="font-mono text-xs text-[var(--accent)]">Status pages</p>
          <h2
            class="text-[length:clamp(1.75rem,3vw,2.25rem)] leading-[1.15] font-semibold tracking-[-0.025em] text-[var(--text-strong)]"
          >
            Give your clients a page they can bookmark.
          </h2>
          <p class="text-[1.0625rem] leading-[1.6] text-[var(--text)]">
            Create a branded status page for every client site. They see uptime, incidents, and
            maintenance windows — you stay in control, and it looks like your work.
          </p>
          <RouterLink
            to="/sign-up"
            class="self-start rounded-lg bg-[var(--accent)] px-5 py-2.5 text-sm font-semibold text-[var(--on-accent)] shadow-[var(--shadow-card)] transition-colors hover:bg-[var(--accent-hover)]"
          >
            Create a status page →
          </RouterLink>

          <!-- The live badge of checkmeup.net's own page, and its embed snippet. -->
          <div class="mt-2 flex min-w-0 flex-col gap-3 border-t border-[var(--border)] pt-5">
            <p class="text-sm text-[var(--text)]">
              Every page has a live badge for a README or a client's footer. This one is ours:
            </p>
            <a :href="statusUrl" class="self-start">
              <img :src="badgeUrl" alt="checkmeup.net status" />
            </a>
            <div
              class="flex min-w-0 flex-col overflow-hidden rounded-xl border border-[var(--border)] bg-[var(--surface)]"
            >
              <div
                class="flex items-center justify-between gap-2 border-b border-[var(--border)] bg-[var(--surface-subtle)] px-2 py-1.5"
              >
                <div class="flex gap-0.5" role="group" aria-label="Snippet format">
                  <button
                    v-for="f in ['markdown', 'html'] as const"
                    :key="f"
                    type="button"
                    class="rounded-md px-2.5 py-1 font-mono text-xs transition-colors hover:cursor-pointer"
                    :class="
                      badgeFormat === f
                        ? 'bg-[var(--surface)] text-[var(--text-strong)] shadow-[var(--shadow-card)]'
                        : 'text-[var(--text-muted)] hover:text-[var(--text)]'
                    "
                    :aria-pressed="badgeFormat === f"
                    @click="badgeFormat = f"
                  >
                    {{ f === 'markdown' ? 'Markdown' : 'HTML' }}
                  </button>
                </div>
                <button
                  type="button"
                  aria-label="Copy the badge snippet"
                  class="rounded-md px-2.5 py-1 text-xs font-semibold text-[var(--accent)] transition-colors hover:cursor-pointer hover:bg-[var(--surface)]"
                  @click="copyBadgeSnippet"
                >
                  {{ copied ? 'Copied!' : 'Copy' }}
                </button>
              </div>
              <code
                class="block px-3 py-2.5 font-mono text-xs leading-relaxed break-all text-[var(--text)]"
                >{{ badgeSnippet }}</code
              >
            </div>
          </div>
        </div>

        <!-- Status page mockup: mirrors the real public page's layout, with
             the kind of client brand and monitors a freelancer would show. -->
        <div
          class="flex flex-col gap-6 rounded-xl border border-[var(--border)] bg-[var(--surface)] p-6 shadow-[var(--shadow-card-hover)] sm:p-8"
        >
          <span class="text-[17px] font-semibold tracking-[-0.03em] text-[var(--text-strong)]"
            >Acme Shop <span class="font-normal text-[var(--text-muted)]">status</span></span
          >
          <div class="flex items-center gap-3">
            <span
              class="h-3 w-3 rounded-full bg-[var(--status-up)] shadow-[0_0_0_5px_var(--accent-wash)]"
            ></span>
            <span class="text-[24px] font-semibold tracking-[-0.03em] text-[var(--text-strong)]"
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
                <span class="inline-flex items-center gap-2 text-[13px] text-[var(--text)]">
                  <span class="h-2 w-2 rounded-full bg-[var(--status-up)]"></span>
                  Operational
                </span>
              </div>
              <CheckStrip size="sm" :checks="ticksFor(row.pct)" />
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Use cases: the jobs people hire it for, before what it costs. -->
    <section class="border-b border-[var(--border)] py-16 sm:py-20">
      <div class="mx-auto max-w-[1140px] px-5 sm:px-10">
        <h2 class="sr-only">Use cases</h2>
        <div class="grid gap-4 md:grid-cols-3">
          <article
            v-for="c in useCases"
            :key="c.title"
            data-testid="use-case"
            class="flex flex-col gap-2 rounded-xl border border-[var(--border)] bg-[var(--surface)] p-5"
          >
            <h3 class="text-[15px] font-semibold text-[var(--text-strong)]">{{ c.title }}</h3>
            <p class="text-sm leading-[1.6] text-[var(--text)]">{{ c.body }}</p>
          </article>
        </div>
      </div>
    </section>

    <!-- Pricing: one table of what differs between plans; what doesn't is
         one line under it. The slider tints the plan that fits. -->
    <section class="border-b border-[var(--border)] py-16 sm:py-20">
      <div class="mx-auto max-w-[1140px] px-5 sm:px-10">
        <div class="mb-8 flex flex-wrap items-end justify-between gap-4">
          <div class="flex max-w-[640px] flex-col gap-3">
            <h2
              class="text-[length:clamp(1.75rem,3vw,2.25rem)] leading-[1.15] font-semibold tracking-[-0.025em] text-[var(--text-strong)]"
            >
              Pay for monitors, not seats.
            </h2>
            <p class="text-[1.0625rem] leading-[1.6] text-[var(--text)]">
              Hobby is free for 10 monitors, no card. Paid plans check every minute and add status
              pages, channels and SMS.
            </p>
          </div>
          <RouterLink
            to="/pricing"
            class="text-sm font-semibold text-[var(--accent)] hover:underline"
          >
            See full pricing details →
          </RouterLink>
        </div>

        <PlanSlider />
        <p class="mt-4 text-[13px] text-[var(--text-muted)]">{{ everyPlan }}</p>
      </div>
    </section>

    <!-- Who runs it: a monitoring tool asks for trust, and a named person
         with a track record earns more of it than another feature list.
         An editorial card, its counter the checks the service ran. -->
    <section class="py-16 sm:py-20">
      <div class="mx-auto max-w-[1140px] px-5 sm:px-10">
        <article
          class="flex flex-col gap-6 rounded-xl border border-[var(--border)] bg-[var(--surface)] p-6 shadow-[var(--shadow-card)] sm:flex-row sm:items-start sm:gap-10 sm:p-10"
        >
          <img
            src="/img/andrew.jpg"
            alt="Andrew Molyuk"
            width="80"
            height="80"
            loading="lazy"
            class="h-20 w-20 flex-shrink-0 rounded-xl border border-[var(--border)] object-cover"
          />
          <div class="flex max-w-[680px] flex-col gap-4">
            <h2
              class="text-[length:clamp(1.5rem,2.6vw,2rem)] leading-[1.15] font-semibold tracking-[-0.025em] text-[var(--text-strong)]"
            >
              Run by an engineer who has kept systems up since 1991.
            </h2>
            <p class="text-[1.0625rem] leading-[1.6] text-[var(--text)]">
              I'm Andrew Molyuk. I spent eight years as CTO of Vidcrunch, where our systems
              handled about 23 billion events a day. Checkmeup is the small, boring tool I wanted
              for my own cron jobs and sites: one Go service, PostgreSQL and one server<template
                v-if="checks"
                >, with every check it runs counted on this page</template
              >.
            </p>
            <p class="text-[1.0625rem] leading-[1.6] text-[var(--text)]">
              The code is public on GitHub and licensed for self-hosting, with every architecture
              decision written down next to it. If Checkmeup ever shuts down, you get 90 days'
              notice and can keep your monitors running on your own server. If something breaks,
              you'll hear it from me.
            </p>
            <div
              class="flex flex-wrap items-center gap-x-6 gap-y-3 border-t border-[var(--border)] pt-4 text-sm font-semibold"
            >
              <span
                v-if="checks"
                data-testid="founder-checks"
                class="rounded-md bg-[var(--surface-subtle)] px-2.5 py-1 font-mono text-[13px] font-normal text-[var(--text-strong)] tabular-nums"
                >{{ checks }}</span
              >
              <RouterLink to="/about" class="text-[var(--accent)] hover:underline"
                >More about me →</RouterLink
              >
              <a
                href="https://github.com/checkmeup/checkmeup"
                target="_blank"
                rel="noopener noreferrer"
                class="text-[var(--accent)] hover:underline"
                >Source on GitHub →</a
              >
            </div>
          </div>
        </article>
      </div>
    </section>

    <CtaBanner
      framed
      title="Find out whether tonight's backup ran."
      subtitle="Free for 10 monitors, no credit card. Paste the curl line and you're done."
    />
  </LandingLayout>
</template>
