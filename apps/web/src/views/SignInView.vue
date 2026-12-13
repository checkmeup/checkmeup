<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AuthLayout from '@/layouts/AuthLayout.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Label from '@/components/ui/Label.vue'
import { api, ApiError } from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import type { User } from '@/stores/auth'
import { intentQuery, parseMonitorIntent } from '@/lib/monitorIntent'
import { providerErrorMessage } from '@/lib/providerSignIn'
import ProviderButtons from '@/components/ProviderButtons.vue'

const router = useRouter()
const route = useRoute()
// A free checker's hand-off (lib/monitorIntent.ts): kept through sign-up so
// the dashboard can offer to monitor what was just checked.
const intent = computed(() => parseMonitorIntent(route.query))
const auth = useAuthStore()

const email = ref('')
const password = ref('')
// A Google or GitHub sign-in that came back refused says why here.
const error = ref(providerErrorMessage(route.query))
const loading = ref(false)

async function submit() {
  error.value = ''
  loading.value = true
  try {
    const user = await api.post<User>('/api/v1/auth/sign-in', {
      email: email.value,
      password: password.value,
    })
    auth.setUser(user)
    router.push({ name: 'dashboard', query: intentQuery(intent.value) })
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) {
      error.value = 'Incorrect email or password.'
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
      <p class="text-sm text-[var(--text-dim)]">Enter your credentials to continue.</p>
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
        />
      </div>

      <div class="space-y-1.5">
        <div class="flex items-center justify-between">
          <Label for="password">Password</Label>
          <RouterLink
            to="/forgot-password"
            class="text-xs text-[var(--text-muted)]"
          >
            Forgot password?
          </RouterLink>
        </div>
        <Input
          id="password"
          v-model="password"
          type="password"
          placeholder="••••••••"
          autocomplete="current-password"
          required
        />
      </div>

      <p v-if="error" class="text-sm text-[var(--status-down)]">{{ error }}</p>

      <Button type="submit" class="w-full" :disabled="loading">
        {{ loading ? 'Signing in…' : 'Sign in' }}
      </Button>
    </form>

    <p class="text-center text-sm text-[var(--text-muted)]">
      No account?
      <RouterLink :to="{ path: '/sign-up', query: intentQuery(intent) }" class="font-medium text-[var(--accent)]">
        Sign up
      </RouterLink>
    </p>
  </AuthLayout>
</template>
