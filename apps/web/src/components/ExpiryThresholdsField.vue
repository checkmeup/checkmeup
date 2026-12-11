<script setup lang="ts">
// The days before expiry an SSL or domain monitor warns at, picked from the
// presets the API accepts (PRD expiry-thresholds). The select works on a
// preset's joined days, since an option's value can't be compared as an array.
import { computed } from 'vue'
import Label from '@/components/ui/Label.vue'
import { EXPIRY_THRESHOLD_PRESETS, thresholdsLabel } from '@/lib/expiryThresholds'

defineProps<{ defaultThresholds: number[] }>()
const model = defineModel<number[]>({ required: true })

const selected = computed({
  get: () => model.value.join(),
  set: (v: string) => {
    model.value = v.split(',').map(Number)
  },
})
</script>

<template>
  <div>
    <Label for="expiryThresholds">Expiry warnings</Label>
    <select
      id="expiryThresholds"
      v-model="selected"
      class="mt-1 w-full h-10 rounded-lg border pl-3 text-sm"
    >
      <option v-for="p in EXPIRY_THRESHOLD_PRESETS" :key="p.join()" :value="p.join()">
        {{ thresholdsLabel(p, defaultThresholds) }}
      </option>
    </select>
    <p class="text-xs mt-1 text-[var(--text-muted)]">
      One warning at each. The monitor reads as expiring soon from the first.
    </p>
  </div>
</template>
