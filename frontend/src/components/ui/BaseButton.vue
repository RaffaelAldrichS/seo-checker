<script setup lang="ts">
import { computed } from 'vue';

const props = defineProps<{
  variant?: 'primary' | 'secondary' | 'danger';
  type?: 'button' | 'submit';
}>();

const variantClasses = computed(() => {
  switch (props.variant) {
    case 'primary':
      return 'bg-brand text-canvas font-semibold hover:bg-brand-dark shadow-[0_1px_2px_rgba(0,0,0,0.5)] active:translate-y-[1px]';
    case 'danger':
      return 'bg-transparent border border-status-error text-status-error hover:bg-status-error/10 active:scale-[0.98]';
    case 'secondary':
    default:
      return 'bg-surface-elevated border border-border-structural text-text-primary hover:bg-surface-secondary active:translate-y-[1px]';
  }
});
</script>

<template>
  <button 
    :type="type || 'button'"
    :class="[
      'inline-flex items-center justify-center gap-2 px-4 py-2 rounded-lg text-sm transition-all duration-200 focus:outline-none focus:ring-2 focus:ring-brand/50',
      variantClasses
    ]"
  >
    <slot />
  </button>
</template>
