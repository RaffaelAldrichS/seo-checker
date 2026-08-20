<script setup lang="ts">
import { computed } from 'vue';
import { formatScore } from '../../utils/format';
import { scoreStatusLabel, scoreTextClass, scoreBarClass } from '../../utils/score';

const props = defineProps<{
  score: number | null;
  label: string;
}>();

const displayScore = computed(() => (props.score === null ? null : formatScore(props.score)));

const statusLabel = computed(() => scoreStatusLabel(props.score));
const textClass = computed(() => scoreTextClass(props.score));
const barClass = computed(() => scoreBarClass(props.score));
</script>

<template>
  <div class="flex flex-col gap-2">
    <div class="flex justify-between items-end">
      <span class="text-xs font-mono font-medium text-text-secondary uppercase">{{ label }}</span>
      <span v-if="score !== null" class="text-xs font-mono" :class="textClass">{{ statusLabel }}</span>
    </div>
    <div class="flex items-center gap-4">
      <span class="text-4xl font-mono font-medium" :class="textClass">
        {{ displayScore ?? '—' }}
      </span>
      <div class="flex-1 max-w-[120px] relative h-1 bg-surface-elevated rounded-full overflow-hidden">
        <div 
          v-if="score !== null"
          class="absolute top-0 left-0 h-full rounded-full transition-[width] duration-(--duration-chart) ease-out"
          :class="barClass"
          :style="{ width: `${score}%` }"
        ></div>
        <!-- Thresholds -->
        <div class="absolute top-0 left-[50%] w-px h-full bg-border-structural z-(--z-base)"></div>
        <div class="absolute top-0 left-[90%] w-px h-full bg-border-structural z-(--z-base)"></div>
      </div>
    </div>
  </div>
</template>
