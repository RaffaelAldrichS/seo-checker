<script setup lang="ts">
import { computed } from 'vue';

const props = defineProps<{
  score: number | null;
  label: string;
}>();

const scoreStatus = computed(() => {
  if (props.score === null) return 'PENDING';
  if (props.score >= 90) return 'GOOD';
  if (props.score >= 70) return 'WATCH';
  if (props.score >= 50) return 'NEEDS IMPROVEMENT';
  return 'POOR';
});

const scoreColorClass = computed(() => {
  if (props.score === null) return 'text-text-muted';
  if (props.score >= 90) return 'text-status-good';
  if (props.score >= 50) return 'text-status-warning'; // WATCH and NEEDS IMPROVEMENT both use warning color
  return 'text-status-error';
});
</script>

<template>
  <div class="flex flex-col gap-2">
    <div class="flex justify-between items-end">
      <span class="text-xs font-mono font-medium text-text-secondary uppercase">{{ label }}</span>
      <span v-if="score !== null" class="text-xs font-mono" :class="scoreColorClass">{{ scoreStatus }}</span>
    </div>
    <div class="flex items-center gap-4">
      <span class="text-4xl font-mono font-medium" :class="scoreColorClass">
        {{ score !== null ? score : '—' }}
      </span>
      <div class="flex-1 max-w-[120px] relative h-1 bg-surface-elevated rounded-full overflow-hidden">
        <div 
          v-if="score !== null"
          class="absolute top-0 left-0 h-full rounded-full transition-all duration-500 ease-out"
          :class="[
            score >= 90 ? 'bg-status-good' : score >= 50 ? 'bg-status-warning' : 'bg-status-error'
          ]"
          :style="{ width: `${score}%` }"
        ></div>
        <!-- Thresholds -->
        <div class="absolute top-0 left-[50%] w-px h-full bg-border-structural z-10"></div>
        <div class="absolute top-0 left-[90%] w-px h-full bg-border-structural z-10"></div>
      </div>
    </div>
  </div>
</template>
