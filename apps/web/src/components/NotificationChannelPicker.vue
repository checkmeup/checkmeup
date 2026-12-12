<script setup lang="ts">
import { computed, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useNotificationChannels } from '@/composables/useNotificationChannels'

const props = defineProps<{
  modelValue: string[]
  // A new monitor starts with every enabled channel selected, as the API
  // would attach them anyway (PRD notification-channels).
  newMonitor?: boolean
}>()
const emit = defineEmits<{ 'update:modelValue': [value: string[]] }>()

const { data, isPending: loading } = useNotificationChannels()
const channels = computed(() => data.value ?? [])

// Selects them once, when the list first loads, so a choice the user makes
// isn't undone when it reloads.
let preselected = false
watch(
  channels,
  (list) => {
    if (!props.newMonitor || preselected || list.length === 0) return
    preselected = true
    emit(
      'update:modelValue',
      list.filter((c) => c.enabled).map((c) => c.id),
    )
  },
  { immediate: true },
)

const typeLabel: Record<string, string> = { telegram: 'Telegram', email: 'Email', sms: 'SMS' }
const selected = computed(() => new Set(props.modelValue))

// Disabled channels are excluded from delivery the same way unselected ones
// are (worker.go's ListMonitorNotificationChannels only joins enabled
// channels), so "selected but all disabled" hits the same fallback as
// "nothing selected" — surface that here too, not just the empty case.
const hasEnabledSelection = computed(() =>
  channels.value.some((c) => c.enabled && selected.value.has(c.id)),
)

function toggle(id: string) {
  if (selected.value.has(id)) {
    emit(
      'update:modelValue',
      props.modelValue.filter((v) => v !== id),
    )
  } else {
    emit('update:modelValue', [...props.modelValue, id])
  }
}
</script>

<template>
  <div class="overflow-hidden rounded-[14px] border border-[var(--border)]">
    <div
      class="border-b border-[var(--border)] bg-[var(--surface-subtle)] px-4 py-2.5 text-[13px] font-medium text-[var(--text-dim)]"
    >
      Notification channels ({{ modelValue.length }} selected)
    </div>
    <div v-if="loading" class="px-4 py-3 text-xs text-[var(--text-muted)]">Loading…</div>
    <div v-else-if="channels.length === 0" class="px-4 py-3 text-xs text-[var(--text-muted)]">
      No channels yet — add one in
      <RouterLink to="/settings" class="underline text-[var(--accent)]">Settings</RouterLink>
      first. Until then, alerts fall back to your account email.
    </div>
    <ul v-else class="max-h-72 overflow-y-auto">
      <li
        v-for="c in channels"
        :key="c.id"
        class="flex items-center gap-3 px-4 py-2.5 cursor-pointer transition-colors border-b last:border-0 border-[var(--border)]"
        @click="toggle(c.id)"
      >
        <div
          class="w-4 h-4 rounded border flex-shrink-0 flex items-center justify-center text-xs font-bold"
          :style="{
            backgroundColor: selected.has(c.id) ? 'var(--accent)' : 'transparent',
            borderColor: selected.has(c.id) ? 'var(--accent)' : 'var(--border-strong)',
            color: 'var(--on-accent)',
          }"
        >
          {{ selected.has(c.id) ? '✓' : '' }}
        </div>
        <span class="text-sm flex-1 truncate text-[var(--text)]">{{ c.name }}</span>
        <span v-if="!c.enabled" class="text-xs flex-shrink-0 text-[var(--status-down)]"
          >disabled</span
        >
        <span class="text-xs flex-shrink-0 text-[var(--text-muted)]">{{ typeLabel[c.type] }}</span>
      </li>
    </ul>
    <p
      v-if="channels.length > 0 && !hasEnabledSelection"
      class="px-4 py-2 text-xs border-t border-[var(--border)] text-[var(--text-muted)]"
    >
      {{ modelValue.length === 0 ? 'No channels selected' : 'All selected channels are disabled' }}
      — alerts will fall back to your account email.
    </p>
  </div>
</template>
