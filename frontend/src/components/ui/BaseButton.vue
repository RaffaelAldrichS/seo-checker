<script setup lang="ts">
import { computed } from 'vue';

const props = defineProps<{
  variant?: 'primary' | 'secondary' | 'danger';
  type?: 'button' | 'submit';
  size?: 'sm' | 'md' | 'lg';
  disabled?: boolean;
}>();

const variantClasses = computed(() => {
  switch (props.variant) {
    case 'primary':
      return 'bg-brand text-canvas font-semibold hover:bg-brand-dark shadow-panel active:translate-y-[1px]';
    case 'danger':
      return 'bg-transparent border border-status-error text-status-error hover:bg-status-error/10 active:scale-[0.98]';
    case 'secondary':
    default:
      return 'bg-surface-elevated border border-border-structural text-text-primary hover:bg-surface-secondary active:translate-y-[1px]';
  }
});

const sizeClasses = computed(() => {
  switch (props.size ?? 'md') {
    case 'sm':
      return 'px-2.5 py-1.5 text-xs gap-1.5';
    case 'lg':
      return 'px-5 py-2.5 text-base gap-2.5';
    case 'md':
    default:
      return 'px-4 py-2 text-sm gap-2';
  }
});
</script>

<template>
  <button 
    :type="type || 'button'"
    :disabled="disabled"
    :class="[
      'inline-flex items-center justify-center rounded-control transition duration-(--duration-fast) focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand/50 focus-visible:ring-offset-2 focus-visible:ring-offset-canvas disabled:opacity-60 disabled:pointer-events-none',
      sizeClasses,
      variantClasses
    ]"
  >
    <slot />
  </button>
</template>
