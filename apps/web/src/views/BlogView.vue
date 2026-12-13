<script setup lang="ts">
import { RouterLink } from 'vue-router'
import LandingLayout from '@/layouts/LandingLayout.vue'
import PageHero from '@/components/PageHero.vue'
import { articlesMeta } from '@/blog/posts'
import { useSeo } from '@/composables/useSeo'

useSeo({
  title: 'Blog: Monitoring Guides and Building Notes — Checkmeup',
  description: 'Monitoring guides, building notes, and the occasional opinion from Checkmeup.',
  path: '/blog',
})

// Release notes are listed on /changelog instead (see BlogPostMeta.kind).
const sortedPosts = [...articlesMeta].reverse()
</script>

<template>
  <LandingLayout>
    <PageHero title="Blog">
      Monitoring guides, building notes, and the occasional opinion. Release notes are in the
      <RouterLink to="/changelog" class="text-[var(--accent)] underline hover:no-underline"
        >changelog</RouterLink
      >.
    </PageHero>

    <section class="mx-auto max-w-page px-4 pb-24 sm:px-6">
      <RouterLink
        v-for="post in sortedPosts"
        :key="post.slug"
        :to="`/blog/${post.slug}`"
        class="group grid gap-x-12 gap-y-2 border-t border-[var(--border)] py-8 md:grid-cols-[260px_minmax(0,1fr)]"
      >
        <div class="text-ui text-[var(--text-muted)]">
          {{ post.date }} · {{ post.readTime }}
        </div>
        <div class="max-w-reading">
          <h2
            class="mb-2 text-title font-semibold text-[var(--text-strong)] decoration-[var(--accent)] underline-offset-4 group-hover:underline"
          >
            {{ post.title }}
          </h2>
          <p class="text-md text-[var(--text-dim)]">{{ post.excerpt }}</p>
        </div>
      </RouterLink>
    </section>
  </LandingLayout>
</template>
