<script setup lang="ts">
import { useHead } from '@unhead/vue'
import LandingLayout from '@/layouts/LandingLayout.vue'
import { faqCategories } from '@/faq/faqs'
import PageHero from '@/components/PageHero.vue'
import SectionNav from '@/components/SectionNav.vue'
import { useSeo } from '@/composables/useSeo'

useSeo({
  title: 'FAQ: Monitors, Alerts, Billing and Privacy — Checkmeup',
  description:
    'Answers on getting started, billing, monitors and alerts, status pages, and privacy for Checkmeup.',
  path: '/faq',
})

// Makes these eligible for Google's expandable FAQ rich results.
const faqSchema = {
  '@context': 'https://schema.org',
  '@type': 'FAQPage',
  mainEntity: faqCategories.flatMap((category) =>
    category.entries.map((faq) => ({
      '@type': 'Question',
      name: faq.q,
      acceptedAnswer: {
        '@type': 'Answer',
        text: faq.a,
      },
    })),
  ),
}

useHead({
  script: [{ type: 'application/ld+json', innerHTML: JSON.stringify(faqSchema) }],
})

const sections = faqCategories.map((c) => ({ id: c.id, label: c.label }))
</script>

<template>
  <LandingLayout>
    <PageHero title="Frequently asked questions">
      Everything in one place — getting started, billing, monitors and alerts, status pages, and
      privacy.
    </PageHero>

    <div class="mx-auto flex max-w-page flex-col gap-12 px-4 pb-24 sm:px-6 lg:flex-row">
      <SectionNav :sections="sections" />

      <div class="min-w-0 max-w-reading flex-1 space-y-16">
        <section v-for="c in faqCategories" :id="c.id" :key="c.id" class="scroll-mt-24">
          <h2 class="mb-2 text-title font-semibold text-[var(--text-strong)]">{{ c.label }}</h2>
          <div class="divide-y divide-[var(--border)]">
            <div v-for="faq in c.entries" :key="faq.q" class="py-5">
              <h3 class="mb-2 text-base font-semibold text-[var(--text-strong)]">{{ faq.q }}</h3>
              <p class="text-base text-[var(--text)]">{{ faq.a }}</p>
            </div>
          </div>
        </section>
      </div>
    </div>
  </LandingLayout>
</template>
