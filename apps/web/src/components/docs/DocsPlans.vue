<script setup lang="ts">
import { RouterLink } from 'vue-router'
</script>

<template>
  <section id="plans" class="scroll-mt-24">
    <h2 class="mb-4 text-title font-semibold text-[var(--text-strong)]">Plans & limits</h2>
    <p class="text-base mb-4 text-[var(--text)]">
      Limits are per organization and apply across all monitor types combined. The free Hobby
      plan is meant to be genuinely usable, not a trial.
    </p>
    <div
      class="overflow-hidden rounded-xl border border-[var(--border)] bg-[var(--surface)] shadow-[var(--shadow-card)]"
    >
      <table class="w-full text-sm tabular-nums">
        <thead>
          <tr class="bg-[var(--surface-subtle)]">
            <th class="px-4 py-2.5 text-left text-ui font-medium text-[var(--text-dim)]">
              Plan
            </th>
            <th class="px-4 py-2.5 text-left text-ui font-medium text-[var(--text-dim)]">
              Monitors
            </th>
            <th class="px-4 py-2.5 text-left text-ui font-medium text-[var(--text-dim)]">
              Status pages
            </th>
            <th class="px-4 py-2.5 text-left text-ui font-medium text-[var(--text-dim)]">
              SMS credits/mo
            </th>
          </tr>
        </thead>
        <tbody>
          <tr class="border-t border-[var(--border)]">
            <td class="px-4 py-3 text-[var(--text-strong)]">Hobby — Free</td>
            <td class="px-4 py-3 text-[var(--text-dim)]">10</td>
            <td class="px-4 py-3 text-[var(--text-dim)]">1</td>
            <td class="px-4 py-3 text-[var(--text-dim)]">—</td>
          </tr>
          <tr class="border-t border-[var(--border)]">
            <td class="px-4 py-3 text-[var(--text-strong)]">Solo — $9/mo</td>
            <td class="px-4 py-3 text-[var(--text-dim)]">30</td>
            <td class="px-4 py-3 text-[var(--text-dim)]">3</td>
            <td class="px-4 py-3 text-[var(--text-dim)]">10</td>
          </tr>
          <tr class="border-t border-[var(--border)]">
            <td class="px-4 py-3 text-[var(--text-strong)]">Startup — $29/mo</td>
            <td class="px-4 py-3 text-[var(--text-dim)]">100</td>
            <td class="px-4 py-3 text-[var(--text-dim)]">10</td>
            <td class="px-4 py-3 text-[var(--text-dim)]">30</td>
          </tr>
          <tr class="border-t border-[var(--border)]">
            <td class="px-4 py-3 text-[var(--text-strong)]">Enterprise — $99/mo</td>
            <td class="px-4 py-3 text-[var(--text-dim)]">1000</td>
            <td class="px-4 py-3 text-[var(--text-dim)]">100</td>
            <td class="px-4 py-3 text-[var(--text-dim)]">100</td>
          </tr>
        </tbody>
      </table>
    </div>
    <p class="text-base mt-4 text-[var(--text)]">
      Keyword monitoring is available on every plan, including Hobby. See the full feature
      comparison for everything else that's the same across every plan.
    </p>
    <p class="text-base mt-4 text-[var(--text)]">
      Paid plans can also be billed <strong class="text-[var(--text-strong)]">annually</strong>
      — two months free compared to paying monthly — toggle it in
      <strong class="text-[var(--text-strong)]">Settings → Billing</strong>.
    </p>
    <RouterLink
      to="/pricing"
      class="hit-area mt-4 inline-flex items-center gap-1 text-sm font-semibold text-[var(--accent)] hover:underline"
    >
      Full pricing details →
    </RouterLink>
  </section>
</template>
