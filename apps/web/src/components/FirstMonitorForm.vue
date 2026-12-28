<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { ApiError } from '@/api/client'
import { monitorsApi } from '@/api/monitors'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import { countFunnelStep } from '@/lib/funnel'
import { NOT_A_URL, normalizeUrl } from '@/lib/monitorIntent'
import { firstUptimeMonitorInput } from '@/lib/signUpMonitor'

// The dashboard's first onboarding step (PRD onboarding): the hero's URL
// field, but for a signed-in user, so it creates the uptime monitor itself and
// opens it. A failure keeps the URL typed and says why under the field.
const router = useRouter()
const url = ref('')
const urlError = ref('')
const submitting = ref(false)

async function startMonitoring() {
  const target = normalizeUrl(url.value)
  if (!target) {
    urlError.value = NOT_A_URL
    return
  }
  urlError.value = ''
  countFunnelStep('dashboard-monitor')
  submitting.value = true
  try {
    const created = await monitorsApi.createUptime(firstUptimeMonitorInput(target))
    await router.push({ name: 'uptime-monitor-detail', params: { id: created.id } })
  } catch (e: unknown) {
    // Anything but the API's own answer means the request never got one.
    urlError.value = e instanceof ApiError ? e.message : "Couldn't reach Checkmeup, try again."
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <form
    class="flex w-full max-w-[480px] flex-col gap-2"
    novalidate
    data-test="first-monitor-form"
    @submit.prevent="startMonitoring"
  >
    <label for="first-monitor-url" class="sr-only">Your website's address</label>
    <div class="flex flex-col gap-2 sm:flex-row">
      <Input
        id="first-monitor-url"
        v-model="url"
        @input="urlError = ''"
        type="url"
        placeholder="Site URL, e.g. yourclient.com"
        autocomplete="url"
        class="h-10 bg-[var(--surface)] aria-invalid:border-[var(--status-down)] sm:flex-1"
        :aria-invalid="urlError ? 'true' : undefined"
      />
      <Button type="submit" :disabled="submitting">Start monitoring</Button>
    </div>
    <p
      v-if="urlError"
      role="alert"
      class="text-ui text-[var(--status-down)]"
      data-test="first-monitor-error"
    >
      {{ urlError }}
    </p>
  </form>
</template>
