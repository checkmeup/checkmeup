<script setup lang="ts">
import LandingLayout from '@/layouts/LandingLayout.vue'
import CtaBanner from '@/components/CtaBanner.vue'
import LabeledSection from '@/components/LabeledSection.vue'
import OwnStatusStrip from '@/components/OwnStatusStrip.vue'
import PageHero from '@/components/PageHero.vue'
import { useSeo } from '@/composables/useSeo'
import { RouterLink } from 'vue-router'

useSeo({
  title: 'About Checkmeup: Who Builds It and Why',
  description:
    'Who builds Checkmeup and why: one developer, no venture money, a boring stack on one server, and monitoring for freelancers and agencies who look after client sites.',
  path: '/about',
})

// The founder's record, as the homepage's key facts give it: figures first,
// what they measure under them.
const facts = [
  { value: 'Since 1991', label: 'writing software' },
  { value: '23B events a day', label: '8 years CTO of Vidcrunch' },
  { value: '3M requests a second', label: 'live TV voting at peak' },
]

const links = [
  { href: 'https://github.com/andrewmolyuk', label: 'GitHub' },
  { href: 'https://linkedin.com/in/andrewmolyuk', label: 'LinkedIn' },
  { href: 'https://andrew.molyuk.com', label: 'andrew.molyuk.com' },
]

// Each value a list of names, so a narrow screen wraps between names and
// never inside one ("kamal-/proxy").
const stack = [
  { label: 'Backend', value: ['Go', 'Chi', 'sqlc', 'goose'] },
  { label: 'Frontend', value: ['Vue 3', 'Vite', 'Pinia', 'Tailwind'] },
  { label: 'Database', value: ['PostgreSQL'] },
  { label: 'Infrastructure', value: ['Hetzner', 'Kamal', 'kamal-proxy'] },
  { label: 'Alerts', value: ['Telegram', 'Slack', 'email', 'SMS', 'webhooks'] },
  { label: 'Billing', value: ['Paddle (Merchant of Record)'] },
]

// Each promise leads with its negation, so a skimmed line never reads as an
// instruction. The last one is the page's strongest; it sits right above the
// closing banner.
const promises = [
  {
    lead: 'No selling or sharing your data.',
    body: 'Your monitors, your alert history, your email: none of it.',
  },
  {
    lead: 'No VC money, and no new pricing model six months after it.',
    body: 'Bootstrapped means the incentives stay aligned with you.',
  },
  {
    lead: 'No features just because competitors have them.',
    body: 'Every addition has a maintenance cost. I would rather keep six kinds of check working well than ship fifteen that work adequately.',
  },
  {
    lead: 'No vague incident updates.',
    body: 'If something breaks, I explain what broke, why, and what changed.',
  },
  {
    lead: 'No shutdown without warning.',
    body: "If Checkmeup ever closes, you get 90 days' notice, and the code stays public and licensed for you to run it yourself.",
  },
]

const textLink =
  'text-[var(--accent)] underline decoration-[var(--accent)]/40 underline-offset-2 transition-colors hover:decoration-[var(--accent)]'
</script>

<template>
  <LandingLayout>
    <PageHero title="Built by one developer, for people who look after other people's sites.">
      <div class="space-y-4">
        <p>
          A cron job silently fails for three days. A certificate expires over a holiday weekend. A
          client's site goes down, and you hear it from the client, not from your own tooling.
        </p>
        <p>
          Checkmeup is the tool I built to catch those first: uptime, cron, SSL, domain, port and
          DNS checks, alerts where you already are, and a status page your clients can check
          themselves.
        </p>
      </div>
    </PageHero>

    <div class="mx-auto max-w-page px-4 pb-16 text-md text-[var(--text)] sm:px-6">
      <!-- The founder's own section, not a LabeledSection: the portrait,
           name and links fill the page grid's left column, beside the
           record and the bio. -->
      <section
        aria-labelledby="founder"
        class="grid gap-x-12 gap-y-6 border-t border-[var(--border)] py-10 md:grid-cols-[260px_minmax(0,1fr)]"
      >
        <div class="flex items-center gap-4 md:flex-col md:items-start">
          <img
            src="/img/andrew.jpg"
            alt="Andrew Molyuk"
            width="160"
            height="160"
            class="h-20 w-20 flex-shrink-0 rounded-2xl border border-[var(--border)] object-cover md:h-40 md:w-40"
          />
          <div class="flex flex-col gap-1">
            <h2 id="founder" class="text-title font-semibold text-[var(--text-strong)]">
              Andrew Molyuk
            </h2>
            <p class="text-sm text-[var(--text-dim)]">Founder, based in Israel</p>
            <ul class="mt-1 flex flex-wrap gap-x-4 gap-y-1 text-sm">
              <li v-for="link in links" :key="link.href">
                <a
                  :href="link.href"
                  target="_blank"
                  rel="noopener noreferrer"
                  :class="['hit-area', textLink]"
                  >{{ link.label }}</a
                >
              </li>
            </ul>
          </div>
        </div>

        <div class="min-w-0 max-w-narrow space-y-6">
          <dl class="grid gap-4 sm:grid-cols-3">
            <div
              v-for="fact in facts"
              :key="fact.value"
              class="flex flex-col-reverse gap-0.5 border-t border-[var(--border)] pt-3"
            >
              <dt class="text-xs text-[var(--text-muted)]">{{ fact.label }}</dt>
              <dd class="font-semibold text-[var(--text-strong)] tabular-nums">
                {{ fact.value }}
              </dd>
            </div>
          </dl>
          <div class="space-y-3">
            <p>
              I've been writing software since 1991: eight years as CTO of Vidcrunch, an ad platform
              processing about 23 billion events a day, live TV voting at peaks of 3 million
              requests a second, and remote engineering teams across two continents.
            </p>
            <p>
              Years of AWS, Kubernetes and microservices taught me that the boring, reliable tools
              are the ones that stay running. So Checkmeup is a Go backend and PostgreSQL on one
              Hetzner server, with no distributed systems until a problem demands them.
            </p>
            <p>
              One server can fail, so an external uptime service watches Checkmeup's own health
              check, which also fails if the checker stops running, and alerts me. Its record is
              below, live.
            </p>
            <p>
              If the API is clunky or the docs are wrong, the person who built it hears about it and
              fixes it. There's no one else.
            </p>
          </div>
        </div>
      </section>

      <LabeledSection title="Checkmeup's own status">
        <template #description>
          The same status page your clients would see, for checkmeup.net itself.
        </template>
        <div class="max-w-narrow">
          <OwnStatusStrip :example-on-failure="false" />
        </div>
      </LabeledSection>

      <LabeledSection title="The stack">
        <template #description>
          Boring by design. Every choice here was made for reliability and simple operations, not to
          look good on a conference slide.
        </template>
        <div class="max-w-narrow">
          <dl>
            <div
              v-for="item in stack"
              :key="item.label"
              class="grid gap-1 border-b border-[var(--border)] py-2.5 first:pt-0 sm:grid-cols-[130px_minmax(0,1fr)] sm:gap-4"
            >
              <dt class="text-sm text-[var(--text-dim)]">{{ item.label }}</dt>
              <dd class="font-mono text-ui text-[var(--text)]">
                <template v-for="(name, i) in item.value" :key="name"
                  ><span class="whitespace-nowrap">{{ name }}</span
                  ><template v-if="i < item.value.length - 1"> · </template></template
                >
              </dd>
            </div>
          </dl>
          <p class="mt-6 text-sm">
            Architecture decisions are documented in the
            <a
              href="https://github.com/checkmeup/checkmeup/tree/main/.about/adr/"
              target="_blank"
              rel="noopener noreferrer"
              :class="textLink"
              >ADR log</a
            >
            in the public repo, including the choices that weren't obvious. What ships, and when, is
            in the <RouterLink to="/changelog" :class="textLink">changelog</RouterLink>.
          </p>
          <p class="mt-3 text-sm">
            The code itself is source-available under the
            <a
              href="https://github.com/checkmeup/checkmeup/blob/main/LICENSE.md"
              target="_blank"
              rel="noopener noreferrer"
              :class="textLink"
              >Business Source License</a
            >: free to read, self-host and modify; the one restriction is reselling Checkmeup itself
            as a competing hosted monitoring service. It converts to Apache 2.0 in 2030.
          </p>
        </div>
      </LabeledSection>

      <LabeledSection title="Get in touch">
        <template #description>
          Questions, bug reports, feature ideas, complaints about the docs: all welcome. There's no
          ticket queue. You reach me, on Israel time.
        </template>
        <div class="flex flex-wrap gap-4">
          <a
            href="mailto:andrew@checkmeup.net"
            class="inline-flex h-10 items-center gap-2 rounded-lg border border-[var(--border-strong)] px-4 text-sm font-medium text-[var(--text)] transition-colors hover:bg-[var(--surface-raised)]"
          >
            <svg
              width="14"
              height="14"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              aria-hidden="true"
            >
              <path
                d="M4 4h16c1.1 0 2 .9 2 2v12c0 1.1-.9 2-2 2H4c-1.1 0-2-.9-2-2V6c0-1.1.9-2 2-2z"
              />
              <polyline points="22,6 12,13 2,6" />
            </svg>
            andrew@checkmeup.net
          </a>
          <a
            href="https://github.com/checkmeup/checkmeup/issues"
            target="_blank"
            rel="noopener noreferrer"
            class="inline-flex h-10 items-center gap-2 rounded-lg border border-[var(--border-strong)] px-4 text-sm font-medium text-[var(--text)] transition-colors hover:bg-[var(--surface-raised)]"
          >
            <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
              <path
                d="M12 0C5.37 0 0 5.37 0 12c0 5.31 3.435 9.795 8.205 11.385.6.105.825-.255.825-.57 0-.285-.015-1.23-.015-2.235-3.015.555-3.795-.735-4.035-1.41-.135-.345-.72-1.41-1.23-1.695-.42-.225-1.02-.78-.015-.795.945-.015 1.62.87 1.845 1.23 1.08 1.815 2.805 1.305 3.495.99.105-.78.42-1.305.765-1.605-2.67-.3-5.46-1.335-5.46-5.925 0-1.305.465-2.385 1.23-3.225-.12-.3-.54-1.53.12-3.18 0 0 1.005-.315 3.3 1.23.96-.27 1.98-.405 3-.405s2.04.135 3 .405c2.295-1.56 3.3-1.23 3.3-1.23.66 1.65.24 2.88.12 3.18.765.84 1.23 1.905 1.23 3.225 0 4.605-2.805 5.625-5.475 5.925.435.375.81 1.095.81 2.22 0 1.605-.015 2.895-.015 3.3 0 .315.225.69.825.57A12.02 12.02 0 0 0 24 12c0-6.63-5.37-12-12-12z"
              />
            </svg>
            Open an issue
          </a>
        </div>
      </LabeledSection>

      <LabeledSection title="Things I won't do">
        <ul class="max-w-narrow space-y-3">
          <li v-for="p in promises" :key="p.lead" class="flex items-start gap-3">
            <span
              class="mt-2.5 h-1.5 w-1.5 flex-shrink-0 rounded-full bg-[var(--accent)]"
              aria-hidden="true"
            ></span>
            <span
              ><strong class="font-semibold text-[var(--text-strong)]">{{ p.lead }}</strong>
              {{ p.body }}</span
            >
          </li>
        </ul>
      </LabeledSection>
    </div>

    <CtaBanner
      title="Put one client's site on it today."
      subtitle="10 monitors free, no card, no expiry date. If something's off, email me."
    />
  </LandingLayout>
</template>
