<script setup lang="ts">
import { onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AuthLayout from '@/layouts/AuthLayout.vue'
import { trackSignUp } from '@/lib/analytics'
import { isProvider } from '@/lib/providerSignIn'
import { rememberSignIn } from '@/lib/lastSignIn'
import { signUpDestination } from '@/lib/signUpDestination'

// Where the API sends a visitor back from Google or GitHub, signed in (PRD
// accounts). A new account has passed the terms page by now (the router
// guard sends it there first); this carries on as the sign-up form would,
// to the hand-off's monitor or plan, or the dashboard.
const route = useRoute()
const router = useRouter()

onMounted(async () => {
  if (isProvider(route.query.via)) rememberSignIn(route.query.via)
  if (isProvider(route.query.new)) trackSignUp(route.query.new)
  await router.replace(await signUpDestination(route.query))
})
</script>

<template>
  <AuthLayout>
    <p class="text-sm text-[var(--text-dim)]">Signing you in…</p>
  </AuthLayout>
</template>
