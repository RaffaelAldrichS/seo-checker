<script setup lang="ts">
import { computed } from 'vue';
import { formatShortDate } from '../../utils/format';

const props = defineProps<{
  points: { t: number; v: number }[];
}>();

const WIDTH = 120;
const HEIGHT = 30;
const PAD = 2;

const hasTrend = computed(() => props.points.length >= 2);

const path = computed(() => {
  if (!hasTrend.value) return '';
  const first = props.points[0]!;
  const last = props.points[props.points.length - 1]!;
  const minT = first.t;
  const maxT = last.t;
  const spanT = maxT - minT || 1;
  const minV = Math.min(...props.points.map((p) => p.v));
  const maxV = Math.max(...props.points.map((p) => p.v));
  const spanV = maxV - minV || 1;
  const x = (t: number) => PAD + ((t - minT) / spanT) * (WIDTH - PAD * 2);
  const y = (v: number) => HEIGHT - PAD - ((v - minV) / spanV) * (HEIGHT - PAD * 2);
  return props.points.map((p, i) => `${i === 0 ? 'M' : 'L'}${x(p.t).toFixed(1)},${y(p.v).toFixed(1)}`).join(' ');
});

const summary = computed(() => {
  if (!hasTrend.value) return 'Not enough audits to show a trajectory.';
  const first = props.points[0]!;
  const last = props.points[props.points.length - 1]!;
  return `Score trajectory, ${formatShortDate(first.t)} ${first.v} to ${formatShortDate(last.t)} ${last.v}.`;
});
</script>

<template>
  <div v-if="hasTrend" class="w-[120px]" role="img" :aria-label="summary">
    <svg :viewBox="`0 0 ${WIDTH} ${HEIGHT}`" class="w-full h-auto overflow-visible" aria-hidden="true">
      <polyline
        :points="path"
        fill="none"
        stroke-width="1.5"
        stroke-linecap="round"
        stroke-linejoin="round"
        :style="{ stroke: 'var(--color-brand)' }"
      />
    </svg>
  </div>
  <span v-else class="text-tech font-mono text-text-muted whitespace-nowrap">NO TREND DATA</span>
</template>