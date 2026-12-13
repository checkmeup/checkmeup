<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useHead } from '@unhead/vue'
import { useRoute, useRouter } from 'vue-router'
import AuthLayout from '@/layouts/AuthLayout.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import PasswordInput from '@/components/ui/PasswordInput.vue'
import Label from '@/components/ui/Label.vue'
import { api, ApiError } from '@/api/client'
import { trackSignUp } from '@/lib/analytics'
import { countFunnelStep } from '@/lib/funnel'
import { createsOnSignUp, signUpMonitorPromise } from '@/lib/signUpMonitor'
import { signUpDestination } from '@/lib/signUpDestination'
import ProviderButtons from '@/components/ProviderButtons.vue'
import { useAuthStore } from '@/stores/auth'
import type { User } from '@/stores/auth'
import { intentQuery, parseMonitorIntent } from '@/lib/monitorIntent'
import { parsePlanChoice } from '@/lib/planChoice'
import { providerErrorMessage, withoutProviderError } from '@/lib/providerSignIn'
import { rememberSignIn } from '@/lib/lastSignIn'
import { plans } from '@/content/home'

const router = useRouter()
const route = useRoute()
// A free checker's hand-off (lib/monitorIntent.ts). An SSL certificate or a
// domain is created right after the account; a DNS host or cron expression
// is kept through sign-up so the dashboard offers its prefilled form.
const intent = computed(() => parseMonitorIntent(route.query))
const creates = computed(() => (intent.value && createsOnSignUp(intent.value) ? intent.value : null))
// A paid plan picked on a public page (lib/planChoice.ts): the account starts
// on Hobby and goes on to that plan's checkout, unless a monitor hand-off
// above takes it elsewhere first.
const plan = computed(() => parsePlanChoice(route.query))
const planPrice = computed(() => plans.find((p) => p.name.toLowerCase() === plan.value)?.price)
const planName = computed(() => (plan.value ? plan.value[0].toUpperCase() + plan.value.slice(1) : ''))
const auth = useAuthStore()

useHead({ title: 'Create account — Checkmeup' })

// Counts the form as opened however the visitor got here: a link inside the
// app loads no page the proxy log would show (lib/funnel.ts).
onMounted(() => countFunnelStep('sign-up'))
// A provider error is shown once: a refresh doesn't bring it back (F7).
onMounted(() => {
  if (route.query.oauth_error) void router.replace({ query: withoutProviderError(route.query) })
})

const email = ref('')
const password = ref('')
const acceptedTerms = ref(false)
// A Google or GitHub sign-up that came back refused says why here.
const error = ref(providerErrorMessage(route.query))
const loading = ref(false)

function validate(): string | null {
  if (password.value.length < 8) return 'Password must be at least 8 characters.'
  if (!acceptedTerms.value) return 'You must accept the Terms of Service and Privacy Policy.'
  return null
}

async function submit() {
  error.value = validate() ?? ''
  if (error.value) return

  loading.value = true
  try {
    const user = await api.post<User>('/api/v1/auth/sign-up', {
      email: email.value,
      password: password.value,
      acceptedTerms: acceptedTerms.value,
    })
    auth.setUser(user)
    rememberSignIn('email')
    trackSignUp()
    await router.push(await signUpDestination(route.query))
  } catch (err) {
    if (err instanceof ApiError && err.status === 409) {
      error.value = 'An account with this email already exists.'
    } else {
      error.value = 'Something went wrong. Please try again.'
    }
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <AuthLayout status-strip>
    <div class="space-y-1">
      <h1 class="text-heading font-semibold text-[var(--text-strong)]">Create account</h1>
      <p v-if="creates" class="text-sm text-[var(--text-dim)]">
        {{ signUpMonitorPromise(creates) }}
      </p>
      <p v-else-if="intent" class="text-sm text-[var(--text-dim)]">
        Free, no card. Next, you'll set up the monitor for
        <span class="font-medium text-[var(--text-strong)]">{{ intent.target }}</span>.
      </p>
      <p v-else-if="plan" class="text-sm text-[var(--text-dim)]" data-testid="plan-choice">
        Free to start, no card. Next, the checkout for
        <span class="font-medium text-[var(--text-strong)]">{{ planName }}</span>, ${{ planPrice }} a
        month.
      </p>
      <p v-else class="text-sm text-[var(--text-dim)]">
        Free for 10 monitors, no card. Your first check runs within minutes.
      </p>
    </div>

    <ProviderButtons />

    <form class="space-y-4" @submit.prevent="submit">
      <div class="space-y-1.5">
        <Label for="email">Email</Label>
        <Input
          id="email"
          v-model="email"
          type="email"
          placeholder="you@example.com"
          autocomplete="email"
          required
          :aria-invalid="error ? 'true' : undefined"
          :aria-describedby="error ? 'sign-up-error' : undefined"
        />
      </div>

      <div class="space-y-1.5">
        <Label for="password">Password</Label>
        <PasswordInput
          id="password"
          v-model="password"
          placeholder="8+ characters"
          autocomplete="new-password"
          required
          :aria-invalid="error ? 'true' : undefined"
          :aria-describedby="error ? 'sign-up-error' : undefined"
        />
      </div>

      <label class="flex items-start gap-2 text-sm text-[var(--text-dim)]">
        <input v-model="acceptedTerms" type="checkbox" class="mt-0.5" />
        <span>
          I agree to the
          <RouterLink to="/terms" target="_blank" class="underline text-[var(--accent)] rounded-sm focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--accent)]"
            >Terms of Service</RouterLink
          >
          and
          <RouterLink to="/privacy" target="_blank" class="underline text-[var(--accent)] rounded-sm focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--accent)]"
            >Privacy Policy</RouterLink
          >.
        </span>
      </label>

      <p v-if="error" id="sign-up-error" role="alert" class="text-sm text-[var(--status-down)]">
        {{ error }}
      </p>

      <!-- Enabled before the terms box is ticked, so a submit says what is missing. -->
      <Button type="submit" class="w-full" :disabled="loading">
        {{ loading ? 'Creating account…' : 'Create account' }}
      </Button>
    </form>

    <p class="text-center text-sm text-[var(--text-muted)]">
      Already have an account?
      <RouterLink :to="{ path: '/sign-in', query: intentQuery(intent) }" class="font-medium text-[var(--accent)] rounded-sm focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--accent)]">
        Sign in
      </RouterLink>
    </p>

    <p class="text-center text-xs text-[var(--text-muted)]">
      Questions?
      <RouterLink class="text-[var(--accent)] rounded-sm focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--accent)]" to="/faq#getting-started">
        See the FAQ
      </RouterLink>
    </p>
  </AuthLayout>
</template>
