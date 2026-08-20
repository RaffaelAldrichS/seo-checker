<script setup lang="ts">
import { computed } from 'vue';

const props = defineProps<{
  status:
    | 'GOOD'
    | 'WATCH'
    | 'NEEDS IMPROVEMENT'
    | 'POOR'
    | 'PENDING'
    | 'RUNNING'
    | 'COMPLETE'
    | 'FAILED'
    | string;
}>();

const statusClasses = computed(() => {
  const st = props.status.toUpperCase();
  if (['GOOD', 'COMPLETE', 'HEALTHY'].includes(st)) return 'bg-status-good/10 text-status-good border-status-good/20';
  if (['NEEDS IMPROVEMENT', 'WARNING', 'WATCH'].includes(st)) return 'bg-status-warning/10 text-status-warning border-status-warning/20';
  if (['POOR', 'FAILED', 'NEEDS ATTENTION', 'ERROR'].includes(st)) return 'bg-status-error/10 text-status-error border-status-error/20';
  return 'bg-surface-elevated text-text-muted border-border-structural';
});
</script>

<template>
  <span 
    :class="[
      'inline-flex items-center justify-center px-2 py-0.5 rounded-full text-tech font-mono font-medium border uppercase',
      statusClasses
    ]"
  >
    <slot>{{ status }}</slot>
  </span>
</template>
