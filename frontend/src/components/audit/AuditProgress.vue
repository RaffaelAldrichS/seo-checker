<script setup lang="ts">
import { computed } from 'vue';

const props = defineProps<{
  status: 'pending' | 'running' | 'done' | 'failed' | null;
}>();

const emit = defineEmits(['retry']);

const statusText = computed(() => {
  switch (props.status) {
    case 'pending': return 'Waiting for audit worker...';
    case 'running': return 'Running Lighthouse...';
    case 'done': return 'Audit completed';
    case 'failed': return 'Audit failed';
    default: return 'No recent audits';
  }
});
</script>

<template>
  <div class="flex flex-col gap-4 py-8 max-w-md mx-auto items-center text-center">
    <div v-if="status === 'running'" class="w-full flex flex-col gap-2">
      <div class="text-sm font-medium text-text-primary uppercase tracking-wide">Analyzing Website</div>
      <div class="text-xs text-text-muted font-mono mb-4">{{ statusText }}</div>
      
      <div class="h-1 w-full bg-surface-elevated overflow-hidden rounded-full relative">
        <div class="absolute top-0 left-0 h-full w-1/3 bg-brand rounded-full animate-slide"></div>
      </div>
    </div>
    
    <div v-else-if="status === 'pending'" class="text-text-secondary text-sm font-mono">
      AUDIT QUEUED<br>
      <span class="text-text-muted mt-2 block">{{ statusText }}</span>
    </div>

    <div v-else-if="status === 'done'" class="text-sm font-mono text-status-good uppercase tracking-wide">
      AUDIT COMPLETE<br>
      <span class="text-text-muted mt-2 block normal-case tracking-normal">{{ statusText }}</span>
    </div>

    <div v-else-if="status === 'failed'" class="text-status-error text-sm font-mono flex flex-col items-center gap-4">
      AUDIT FAILED<br>
      <span class="text-text-muted mt-2 block">We couldn't complete this audit.</span>
      <button @click="emit('retry')" class="text-xs px-3 py-1.5 border border-status-error rounded-control text-status-error hover:bg-status-error/10 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-status-error/50">Retry Audit</button>
    </div>
  </div>
</template>

<style>
@media (prefers-reduced-motion: reduce) {
  .animate-slide {
    animation: none;
  }
}
</style>
