<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import AppLayout from '@/layouts/AppLayout.vue'
import Button from '@/components/ui/Button.vue'
import type { StatusPage } from '@/api/statusPages'
import { useStatusPages } from '@/composables/useStatusPages'

const router = useRouter()
const { data, isPending: loading, error: queryError, refetch } = useStatusPages()
const pages = computed<StatusPage[]>(() => data.value ?? [])
const error = computed(() => queryError.value?.message ?? '')

function load() {
  refetch()
}
</script>

<template>
  <AppLayout>
    <div class="mx-auto max-w-[1200px] px-4 pt-8 pb-20 md:px-6">
      <div class="flex items-center justify-between mb-6">
        <h1 class="text-[30px] leading-[1.1] font-semibold tracking-[-0.035em] text-[var(--text-strong)] md:text-[34px]">Status pages</h1>
        <Button @click="router.push({ name: 'status-page-create' })">Create page</Button>
      </div>

      <div v-if="loading" class="text-sm text-[var(--text-muted)]">Loading…</div>

      <div v-else-if="error" class="border-y border-[var(--border)] py-12 text-center">
        <p class="text-sm mb-4 text-[var(--status-down)]">{{ error }}</p>
        <Button variant="secondary" size="sm" @click="load">Try again</Button>
      </div>

      <div
        v-else-if="pages.length === 0"
        class="border-y border-[var(--border)] py-16 text-center"
      >
        <p class="text-sm mb-4 text-[var(--text-muted)]">
          No status pages yet. Create one to give your users a public health dashboard.
        </p>
        <Button @click="router.push({ name: 'status-page-create' })">Create your first page</Button>
      </div>

      <template v-else>
        <!-- Mobile cards -->
        <div class="md:hidden divide-y divide-[var(--border)] rounded-[14px] border border-[var(--border)]">
          <div
            v-for="p in pages"
            :key="p.id"
            class="cursor-pointer p-4 transition-colors hover:bg-[var(--surface-subtle)]"
            @click="router.push({ name: 'status-page-detail', params: { id: p.id } })"
          >
            <div class="flex items-center justify-between mb-1">
              <span class="font-medium text-sm text-[var(--text-strong)]">{{ p.title }}</span>
              <a
                :href="p.publicUrl"
                target="_blank"
                rel="noopener"
                class="text-xs underline text-[var(--text-muted)]"
                @click.stop
              >
                View →
              </a>
            </div>
            <span class="font-mono text-xs text-[var(--text-dim)]">/status/{{ p.slug }}</span>
          </div>
        </div>

        <!-- Desktop table -->
        <div class="hidden overflow-hidden rounded-[14px] border border-[var(--border)] md:block">
          <table class="w-full text-sm">
            <thead>
              <tr class="bg-[var(--surface-subtle)]">
                <th class="text-left px-4 py-2.5 font-medium text-[12.5px] text-[var(--text-dim)]">Title</th>
                <th class="text-left px-4 py-2.5 font-medium text-[12.5px] text-[var(--text-dim)]">Slug</th>
                <th class="text-left px-4 py-2.5 font-medium text-[12.5px] text-[var(--text-dim)]">Public URL</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="p in pages"
                :key="p.id"
                class="cursor-pointer border-t border-[var(--border)] transition-colors hover:bg-[var(--surface-subtle)]"
                @click="router.push({ name: 'status-page-detail', params: { id: p.id } })"
              >
                <td class="px-4 py-3 font-medium text-[var(--text-strong)]">{{ p.title }}</td>
                <td class="px-4 py-3 font-mono text-xs text-[var(--text-dim)]">/status/{{ p.slug }}</td>
                <td class="px-4 py-3">
                  <a
                    :href="p.publicUrl"
                    target="_blank"
                    rel="noopener"
                    class="text-xs underline text-[var(--text-muted)]"
                    @click.stop
                  >
                    View →
                  </a>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>
    </div>
  </AppLayout>
</template>
