<script setup lang="ts">
import { computed } from "vue";
import { RouterLink } from "vue-router";
import IncludedIcon from "@/components/IncludedIcon.vue";
import { plans, planRows } from "@/content/home";

// The plan comparison: one column per plan, one row per thing that differs,
// with a sign-up button under each plan. The landing page and the monitor
// type pages show the same table. `fits` names the plan to tint instead of
// the plans' own highlight: the one that fits the landing page's slider.
const props = defineProps<{ fits?: string }>();

function tinted(plan: { name: string; highlight: boolean }) {
  return props.fits === undefined ? plan.highlight : plan.name === props.fits;
}

// Phones hide the descriptions and the row of buttons, which don't fit four
// columns across; under the table they get the tinted plan's own.
const chosen = computed(() => plans.find(tinted) ?? plans[0]);
</script>

<template>
  <div class="flex flex-col gap-3">
    <div class="overflow-x-auto rounded-xl border border-[var(--border)]">
      <!-- Fixed layout so the four plan columns are equal, whatever their
         descriptions' lengths; the label column takes a set share. On
         phones the label column collapses and each label gets its own
         full-width line above its values, so the plan columns get the
         whole width ("Enterprise" overflows a quarter of what's left). -->
      <table
        class="w-full table-fixed border-collapse text-left text-ui sm:text-sm"
      >
        <colgroup>
          <col class="w-0 sm:w-[24%]" />
          <col v-for="plan in plans" :key="plan.name" />
        </colgroup>
        <thead>
          <!-- Top-aligned, so each plan's name and price sit on one line across
             the row, however many lines its description wraps to. -->
          <tr class="align-top">
            <!-- On phones the label cells stay, empty and zero-wide, rather than
               display:none: a table with a cell removed fills its columns from
               the left, which put Hobby into the zero-wide label column. -->
            <th scope="col" class="py-4 sm:px-5">
              <span class="sr-only">Plan</span>
            </th>
            <th
              v-for="plan in plans"
              :key="plan.name"
              scope="col"
              class="px-2 py-4 font-normal transition-colors sm:px-5"
              :class="
                tinted(plan)
                  ? 'bg-[color-mix(in_srgb,var(--accent)_6%,var(--bg))]'
                  : ''
              "
              :data-fits="
                fits !== undefined && plan.name === fits ? '' : undefined
              "
            >
              <span
                class="block text-xs font-semibold text-[var(--text-strong)] sm:text-sm"
                >{{ plan.name }}</span
              >
              <span
                class="block text-title font-semibold text-[var(--text-strong)]"
              >
                {{ plan.price === 0 ? "Free" : `$${plan.price}`
                }}<span
                  v-if="plan.price > 0"
                  class="text-xs font-normal tracking-normal text-[var(--text-dim)]"
                  >/mo</span
                >
              </span>
              <span
                class="block text-xs text-[var(--text-dim)] max-sm:hidden"
                >{{ plan.description }}</span
              >
            </th>
          </tr>
        </thead>
        <tbody>
          <template v-for="row in planRows" :key="row.label">
            <tr class="border-t border-[var(--border)] sm:hidden">
              <td colspan="5" class="px-2 pt-3 text-xs text-[var(--text-dim)]">
                {{ row.label }}
              </td>
            </tr>
            <tr class="sm:border-t sm:border-[var(--border)]">
              <th
                scope="row"
                class="py-3 font-normal text-[var(--text-dim)] sm:px-5"
              >
                <span class="max-sm:sr-only">{{ row.label }}</span>
              </th>
              <td
                v-for="(value, i) in row.values"
                :key="i"
                class="px-2 py-3 font-mono text-[var(--text-strong)] transition-colors sm:px-5"
                :class="
                  tinted(plans[i])
                    ? 'bg-[color-mix(in_srgb,var(--accent)_6%,var(--bg))]'
                    : ''
                "
              >
                <IncludedIcon v-if="value === '✓'" class="align-middle" />
                <template v-else>{{ value }}</template>
              </td>
            </tr>
          </template>
          <tr class="border-t border-[var(--border)] max-sm:hidden">
            <td class="px-5 py-4"></td>
            <td
              v-for="plan in plans"
              :key="plan.name"
              class="px-5 py-4 transition-colors"
              :class="
                tinted(plan)
                  ? 'bg-[color-mix(in_srgb,var(--accent)_6%,var(--bg))]'
                  : ''
              "
            >
              <RouterLink
                to="/sign-up"
                class="block rounded-lg px-3 py-2 text-center text-sm font-semibold whitespace-nowrap transition-colors"
                :class="
                  tinted(plan)
                    ? 'bg-[var(--accent)] text-[var(--on-accent)] hover:bg-[var(--accent-hover)]'
                    : 'border border-[var(--border-strong)] text-[var(--text-strong)] hover:bg-[var(--surface-raised)]'
                "
              >
                {{ plan.cta }}
              </RouterLink>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div
      v-if="chosen"
      data-testid="plan-phone-cta"
      class="flex flex-col gap-2.5 sm:hidden"
    >
      <p class="text-ui text-[var(--text-dim)]">
        <span class="font-semibold text-[var(--text-strong)]"
          >{{ chosen.name }}:</span
        >
        {{ chosen.description }}
      </p>
      <RouterLink
        to="/sign-up"
        class="block rounded-lg bg-[var(--accent)] px-4 py-3 text-center text-md font-semibold text-[var(--on-accent)] transition-colors hover:bg-[var(--accent-hover)]"
      >
        {{ chosen.cta }}
      </RouterLink>
    </div>
  </div>
</template>
