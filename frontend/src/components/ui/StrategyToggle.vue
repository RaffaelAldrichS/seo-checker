<script setup lang="ts">
import { PhDeviceMobile, PhDesktop } from '@phosphor-icons/vue';

export type DeviceStrategy = 'mobile' | 'desktop';

const props = defineProps<{ modelValue: DeviceStrategy }>();
const emit = defineEmits<{ (e: 'update:modelValue', v: DeviceStrategy): void }>();

const OPTIONS: { value: DeviceStrategy; label: string }[] = [
  { value: 'mobile', label: 'Mobile' },
  { value: 'desktop', label: 'Desktop' },
];
</script>

<template>
  <div class="flex items-center gap-1 border border-border-structural rounded-control p-0.5" role="tablist" aria-label="Device strategy">
    <button
      v-for="opt in OPTIONS"
      :key="opt.value"
      role="tab"
      :aria-selected="modelValue === opt.value"
      class="flex items-center gap-1.5 px-3 py-1.5 rounded-control text-xs font-mono transition-colors duration-(--duration-fast) focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand/50"
      :class="modelValue === opt.value
        ? 'bg-surface-elevated border border-brand text-brand'
        : 'border border-transparent text-text-muted hover:text-text-primary'"
      @click="emit('update:modelValue', opt.value)"
    >
      <PhDeviceMobile v-if="opt.value === 'mobile'" class="w-3.5 h-3.5" weight="regular" />
      <PhDesktop v-else class="w-3.5 h-3.5" weight="regular" />
      {{ opt.label }}
    </button>
  </div>
</template>