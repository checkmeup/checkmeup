<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import MonitorFormPage from '@/components/MonitorFormPage.vue'
import Input from '@/components/ui/Input.vue'
import Label from '@/components/ui/Label.vue'
import { monitorsApi } from '@/api/monitors'
import { ApiError } from '@/api/client'
import NotificationChannelPicker from '@/components/NotificationChannelPicker.vue'
import ProjectField from '@/components/ProjectField.vue'
import ExpiryThresholdsField from '@/components/ExpiryThresholdsField.vue'
import { DEFAULT_DOMAIN_EXPIRY_THRESHOLDS } from '@/lib/expiryThresholds'
import { useDomainMonitor } from '@/composables/useDomainMonitors'

const router = useRouter()
const route = useRoute()
const id = route.params.id as string

const name = ref('')
const domain = ref('') // read-only; passed through on save
const alertsEnabled = ref(true)
const alertAfterNFailures = ref(0)
const maxAlertsPerIncident = ref(3)
const expiryThresholds = ref([...DEFAULT_DOMAIN_EXPIRY_THRESHOLDS])
const channelIds = ref<string[]>([])
const projectId = ref<string | null>(null)
const submitting = ref(false)
const error = ref('')
const limitReached = ref(false)

const alertLimitOptions = [
  { label: '1 time', value: 1 },
  { label: '2 times', value: 2 },
  { label: '3 times (default)', value: 3 },
  { label: '5 times', value: 5 },
  { label: '10 times', value: 10 },
]

const alertFilterOptions = [
  { label: 'Alert immediately (default)', value: 0 },
  { label: 'Skip first 1 failure', value: 1 },
  { label: 'Skip first 2 failures', value: 2 },
  { label: 'Skip first 3 failures', value: 3 },
  { label: 'Skip first 5 failures', value: 5 },
]

const { data: monitor, isPending: loading, error: loadError } = useDomainMonitor(id)
watch(
  monitor,
  (m) => {
    if (!m) return
    name.value = m.name
    domain.value = m.domain
    alertsEnabled.value = m.alertsEnabled
    alertAfterNFailures.value = m.alertAfterNFailures
    maxAlertsPerIncident.value = m.maxAlertsPerIncident
    expiryThresholds.value = m.expiryThresholds
    channelIds.value = m.channelIds ?? []
    projectId.value = m.projectId ?? null
  },
  { immediate: true },
)
watch(loadError, (e) => {
  if (e) error.value = e.message
})

async function submit() {
  error.value = ''
  limitReached.value = false
  if (!name.value.trim()) {
    error.value = 'Name is required'
    return
  }

  submitting.value = true
  try {
    await monitorsApi.updateDomain(id, {
      name: name.value.trim(),
      domain: domain.value,
      alertsEnabled: alertsEnabled.value,
      alertAfterNFailures: alertAfterNFailures.value,
      maxAlertsPerIncident: maxAlertsPerIncident.value,
      expiryThresholds: expiryThresholds.value,
      channelIds: channelIds.value,
      projectId: projectId.value,
    })
    router.push({ name: 'domain-monitor-detail', params: { id } })
  } catch (e: unknown) {
    if (e instanceof ApiError && e.code === 'plan_limit_reached') {
      limitReached.value = true
      error.value = e.message
    } else {
      error.value = e instanceof Error ? e.message : 'Failed to update monitor'
    }
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <MonitorFormPage
    title="Edit domain monitor"
    :back-to="{ name: 'domain-monitor-detail', params: { id } }"
    submit-label="Save changes"
    submitting-label="Saving…"
    :error="error"
    :submitting="submitting"
    :limit-reached="limitReached"
    :loading="loading"
    @submit="submit"
  >
    <div>
      <Label for="name">Name</Label>
      <Input id="name" v-model="name" class="mt-1" required />
    </div>

    <div>
      <Label>Domain</Label>
      <p class="mt-1 text-sm font-mono text-[var(--text-dim)]">{{ domain }}</p>
      <p class="text-xs mt-0.5 text-[var(--text-muted)]">
        To change the domain, delete this monitor and create a new one.
      </p>
    </div>

    <div class="flex items-center gap-3">
      <input id="alerts" v-model="alertsEnabled" type="checkbox" class="rounded" />
      <Label for="alerts" class="cursor-pointer">Send alerts</Label>
    </div>

    <ExpiryThresholdsField
      v-model="expiryThresholds"
      :default-thresholds="DEFAULT_DOMAIN_EXPIRY_THRESHOLDS"
    />

    <div>
      <Label for="alertLimit">Alert limit per expiry cycle</Label>
      <select
        id="alertLimit"
        v-model="maxAlertsPerIncident"
        class="mt-1 w-full h-10 rounded-lg border pl-3 text-sm"
      >
        <option v-for="opt in alertLimitOptions" :key="opt.value" :value="opt.value">
          {{ opt.label }}
        </option>
      </select>
      <p class="text-xs mt-1 text-[var(--text-muted)]">
        Stop alerting after this many notifications. Resets on renewal.
      </p>
    </div>

    <div>
      <Label for="alertFilter">Alert filter</Label>
      <select
        id="alertFilter"
        v-model="alertAfterNFailures"
        class="mt-1 w-full h-10 rounded-lg border pl-3 text-sm"
      >
        <option v-for="opt in alertFilterOptions" :key="opt.value" :value="opt.value">
          {{ opt.label }}
        </option>
      </select>
      <p class="text-xs mt-1 text-[var(--text-muted)]">
        Suppress alerts until N consecutive check cycles detect the issue. Resets on renewal.
      </p>
    </div>

    <ProjectField v-model="projectId" />

    <NotificationChannelPicker v-model="channelIds" />
  </MonitorFormPage>
</template>
