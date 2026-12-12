<script setup lang="ts">
import { computed, ref } from 'vue'
import Button from '@/components/ui/Button.vue'
import LabeledSection from '@/components/LabeledSection.vue'
import Input from '@/components/ui/Input.vue'
import Label from '@/components/ui/Label.vue'
import { apiKeysApi, type ApiKeyScope, type CreatedApiKey } from '@/api/apiKeys'
import { useApiKeys } from '@/composables/useApiKeys'

const { data, isPending: loading, refetch } = useApiKeys()
const keys = computed(() => data.value ?? [])

const showForm = ref(false)
const label = ref('')
const scope = ref<ApiKeyScope>('read_only')
const creating = ref(false)
const formError = ref('')
const revokingId = ref('')

// Shown once, right after creation — the raw key is never retrievable again.
const createdKey = ref<CreatedApiKey | null>(null)
const copied = ref(false)

const scopeLabels: Record<ApiKeyScope, string> = {
  read_only: 'Read-only',
  read_write: 'Read-write',
}

// Mirrors the small per-view relative-time helper used elsewhere (e.g.
// NotificationChannelsCard.vue) rather than a new shared util.
function relativeTime(iso: string | null): string {
  if (!iso) return 'Never used'
  const diff = Date.now() - new Date(iso).getTime()
  const m = Math.floor(diff / 60000)
  const h = Math.floor(m / 60)
  if (m < 1) return 'used just now'
  if (m < 60) return `used ${m} min ago`
  if (h < 24) return `used ${h}h ago`
  return `used ${Math.floor(h / 24)}d ago`
}

function formatDate(iso: string): string {
  return new Date(iso).toLocaleDateString(undefined, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
  })
}

function startCreate() {
  label.value = ''
  scope.value = 'read_only'
  formError.value = ''
  showForm.value = true
}

function cancelForm() {
  showForm.value = false
}

async function create() {
  creating.value = true
  formError.value = ''
  try {
    createdKey.value = await apiKeysApi.create(label.value.trim(), scope.value)
    showForm.value = false
    await refetch()
  } catch (e: unknown) {
    formError.value = e instanceof Error ? e.message : 'Failed to generate key'
  } finally {
    creating.value = false
  }
}

function copyKey() {
  if (!createdKey.value) return
  navigator.clipboard.writeText(createdKey.value.key)
  copied.value = true
}

function dismissCreatedKey() {
  createdKey.value = null
  copied.value = false
}

async function revoke(id: string) {
  revokingId.value = id
  try {
    await apiKeysApi.revoke(id)
    await refetch()
  } finally {
    revokingId.value = ''
  }
}
</script>

<template>
  <LabeledSection title="API keys">
    <template #description>
      Generate a key to read monitor status from scripts, CI pipelines, or third-party integrations,
      or to use Checkmeup from an AI assistant through the MCP server, via
      <code class="rounded-md bg-[var(--surface-raised)] px-1.5 py-0.5 font-mono text-[0.85em]"
        >X-API-Key</code
      >.
    </template>


    <div
      v-if="createdKey"
      class="mb-5 space-y-3 rounded-[14px] bg-[var(--accent-wash)] p-5"
    >
      <p class="text-sm font-medium text-[var(--text-strong)]">
        Copy this key now — you won't be able to see it again.
      </p>
      <div class="flex items-center gap-2">
        <code
          class="flex-1 text-xs px-3 py-2 rounded-md truncate bg-[var(--surface-subtle)] text-[var(--text-dim)]"
        >
          {{ createdKey.key }}
        </code>
        <Button variant="secondary" size="sm" @click="copyKey">{{
          copied ? 'Copied!' : 'Copy'
        }}</Button>
      </div>
      <Button size="sm" @click="dismissCreatedKey">Done</Button>
    </div>

    <div v-if="loading" class="text-sm text-[var(--text-muted)]">Loading…</div>

    <ul v-else-if="keys.length > 0" class="mb-5 divide-y divide-[var(--border)] rounded-[14px] border border-[var(--border)]">
      <li
        v-for="k in keys"
        :key="k.id"
        class="flex items-center gap-3 px-4 py-3"
      >
        <div class="flex-1 min-w-0">
          <p class="text-sm truncate text-[var(--text)]">{{ k.label || '(no label)' }}</p>
          <p class="text-xs truncate font-mono text-[var(--text-muted)]">
            {{ k.keyPrefix }}… · {{ scopeLabels[k.scope] }} · created {{ formatDate(k.createdAt) }} ·
            {{ relativeTime(k.lastUsedAt) }}
          </p>
        </div>
        <Button variant="secondary" size="sm" :disabled="revokingId === k.id" @click="revoke(k.id)">
          {{ revokingId === k.id ? 'Revoking…' : 'Revoke' }}
        </Button>
      </li>
    </ul>
    <p v-else class="text-sm mb-5 text-[var(--text-muted)]">No API keys yet.</p>

    <Button v-if="!showForm" variant="secondary" @click="startCreate">+ Generate key</Button>

    <div
      v-else
      class="space-y-4 rounded-[14px] bg-[var(--surface-subtle)] p-5"
    >
      <div>
        <Label for="key-label">Label (optional)</Label>
        <Input id="key-label" v-model="label" placeholder="e.g. CI integration" class="mt-1" />
      </div>

      <fieldset class="space-y-2">
        <legend class="text-sm font-medium text-[var(--text-strong)]">Access</legend>
        <label class="flex items-center gap-2 text-sm text-[var(--text)]">
          <input id="key-scope-read-only" v-model="scope" type="radio" value="read_only" name="key-scope" />
          Read-only — reads monitor status through the public API and the MCP server.
        </label>
        <label class="flex items-center gap-2 text-sm text-[var(--text)]">
          <input id="key-scope-read-write" v-model="scope" type="radio" value="read_write" name="key-scope" />
          Read-write — can also create monitors through the MCP server.
        </label>
      </fieldset>

      <div class="flex items-center gap-3">
        <Button :disabled="creating" @click="create">
          {{ creating ? 'Generating…' : 'Generate key' }}
        </Button>
        <Button variant="secondary" type="button" @click="cancelForm">Cancel</Button>
      </div>

      <p v-if="formError" class="text-sm text-[var(--status-down)]">{{ formError }}</p>
    </div>
  </LabeledSection>
</template>
