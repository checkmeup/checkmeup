<script setup lang="ts">
import { useRoute } from 'vue-router'
import { computed } from 'vue'
import { useAuthProviders } from '@/composables/useAuthProviders'
import { lastSignIn, lastUsedFirst } from '@/lib/lastSignIn'
import { providerLabels, providerStartUrl } from '@/lib/providerSignIn'

// "Continue with Google / GitHub" above the email form on the sign-in and
// sign-up pages (PRD accounts): full-page links to the API, which carries the
// page's hand-off through the provider. Only providers the server has on.
const route = useRoute()
// From sign-up, a failed sign-in comes back to sign-up rather than sign-in.
const from = route.name === 'sign-up' ? 'sign-up' : undefined
const { data } = useAuthProviders()
// The provider this browser last signed in with goes first, marked (F8).
const last = lastSignIn()
const providers = computed(() => (data.value ? lastUsedFirst(data.value, last) : undefined))
</script>

<template>
  <div v-if="providers?.length" class="space-y-4" data-testid="provider-buttons">
    <div class="flex flex-col gap-2">
      <a
        v-for="p in providers"
        :key="p"
        :href="providerStartUrl(p, route.query, from)"
        class="inline-flex h-10 items-center justify-center gap-2 rounded-lg border border-[var(--border-strong)] px-4 text-sm font-medium text-[var(--text)] transition-colors hover:bg-[var(--surface-raised)] focus-visible:ring-2 focus-visible:ring-[var(--accent)] focus-visible:outline-none"
      >
        <img v-if="p === 'google'" src="/img/google-g.svg" alt="" width="16" height="16" />
        <svg v-else width="16" height="16" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
          <path d="M12 0C5.37 0 0 5.37 0 12c0 5.31 3.435 9.795 8.205 11.385.6.105.825-.255.825-.57 0-.285-.015-1.23-.015-2.235-3.015.555-3.795-.735-4.035-1.41-.135-.345-.72-1.41-1.23-1.695-.42-.225-1.02-.78-.015-.795.945-.015 1.62.87 1.845 1.23 1.08 1.815 2.805 1.305 3.495.99.105-.78.42-1.305.765-1.605-2.67-.3-5.46-1.335-5.46-5.925 0-1.305.465-2.385 1.23-3.225-.12-.3-.54-1.53.12-3.18 0 0 1.005-.315 3.3 1.23.96-.27 1.98-.405 3-.405s2.04.135 3 .405c2.295-1.56 3.3-1.23 3.3-1.23.66 1.65.24 2.88.12 3.18.765.84 1.23 1.905 1.23 3.225 0 4.605-2.805 5.625-5.475 5.925.435.375.81 1.095.81 2.22 0 1.605-.015 2.895-.015 3.3 0 .315.225.69.825.57A12.02 12.02 0 0 0 24 12c0-6.63-5.37-12-12-12z" />
        </svg>
        Continue with {{ providerLabels[p] }}
        <span
          v-if="p === last"
          class="rounded-full bg-[var(--accent-wash)] px-2 py-0.5 text-xs font-medium text-[var(--accent)]"
          >Last used</span
        >
      </a>
    </div>
    <p class="text-center text-xs text-[var(--text-muted)]">
      We only ask for your email address. No access to your code.
    </p>
    <div class="flex items-center gap-3 text-xs text-[var(--text-muted)]">
      <span class="h-px flex-1 bg-[var(--border)]"></span>
      or with email
      <span class="h-px flex-1 bg-[var(--border)]"></span>
    </div>
  </div>
</template>
