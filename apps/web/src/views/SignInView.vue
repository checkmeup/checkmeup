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
import { useAuthStore } from '@/stores/auth'
import type { User } from '@/stores/auth'
import { intentQuery, parseMonitorIntent } from '@/lib/monitorIntent'
import { providerErrorMessage, withoutProviderError } from '@/lib/providerSignIn'
import { rememberSignIn } from '@/lib/lastSignIn'
import ProviderButtons from '@/components/ProviderButtons.vue'

const router = useRouter()
const route = useRoute()
// A free checker's hand-off (lib/monitorIntent.ts): kept through sign-up so
// the dashboard can offer to monitor what was just checked.
const intent = computed(() => parseMonitorIntent(route.query))
const auth = useAuthStore()

useHead({ title: 'Sign in — Checkmeup' })

const email = ref('')
const password = ref('')
// A Google or GitHub sign-in that came back refused says why here.
const error = ref(providerErrorMessage(route.query))
const loading = ref(false)
// Shown once: a refresh or a bookmark doesn't bring the error back (F7).
onMounted(() => {
  if (route.query.oauth_error) void router.replace({ query: withoutProviderError(route.query) })
})

async function submit() {
  error.value = ''
  loading.value = true
  try {
    const user = await api.post<User>('/api/v1/auth/sign-in', {
      email: email.value,
      password: password.value,
    })
    auth.setUser(user)
    rememberSignIn('email')
    router.push({ name: 'dashboard', query: intentQuery(intent.value) })
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) {
      // An account made with Google or GitHub, or whose password went when
      // one was linked, has no password: say so to everyone, which tells
      // nobody whether an account exists.
      error.value = 'Incorrect email or password. If you signed up with Google or GitHub, continue with it above.'
    } else {
      error.value = 'Something went wrong. Please try again.'
    }
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <AuthLayout>
    <div class="space-y-1">
      <h1 class="text-heading font-semibold text-[var(--text-strong)]">Sign in</h1>
      <p class="text-sm text-[var(--text-dim)]">Welcome back. Your monitors kept checking while you were away.</p>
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
          :aria-describedby="error ? 'sign-in-error' : undefined"
        />
      </div>

      <div class="space-y-1.5">
        <Label for="password">Password</Label>
        <PasswordInput
          id="password"
          v-model="password"
          autocomplete="current-password"
          required
          :aria-invalid="error ? 'true' : undefined"
          :aria-describedby="error ? 'sign-in-error' : undefined"
        />
        <!-- After the field, so Tab goes from Email straight to Password. -->
        <div class="flex justify-end">
          <RouterLink
            to="/forgot-password"
            class="hit-area text-ui text-[var(--text-dim)] hover:text-[var(--text-strong)] rounded-sm focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--accent)]"
          >
            Forgot password?
          </RouterLink>
        </div>
      </div>

      <p v-if="error" id="sign-in-error" role="alert" class="text-sm text-[var(--status-down)]">
        {{ error }}
      </p>

      <Button type="submit" class="w-full" :disabled="loading">
        {{ loading ? 'Signing in…' : 'Sign in' }}
      </Button>
    </form>

    <p class="text-center text-sm text-[var(--text-muted)]">
      New to Checkmeup?
      <RouterLink :to="{ path: '/sign-up', query: intentQuery(intent) }" class="font-medium text-[var(--accent)] rounded-sm focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--accent)]">
        Start free
      </RouterLink>
    </p>
  </AuthLayout>
</template>
