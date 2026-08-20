<script setup lang="ts">
const model = defineModel<string | number>({ required: true });

defineProps<{
  id: string;
  label: string;
  type?: string;
  placeholder?: string;
  helper?: string | null;
  error?: string | null;
  required?: boolean;
}>();

defineSlots<{
  default?: () => unknown;
}>();
</script>

<template>
  <div class="flex flex-col gap-2">
    <label :for="id" class="text-tech font-mono font-medium text-text-primary uppercase tracking-wide">
      {{ label }}
    </label>
    <slot>
      <input
        :id="id"
        :type="type ?? 'text'"
        :placeholder="placeholder"
        :required="required"
        :value="model"
        @input="model = ($event.target as HTMLInputElement).value"
        class="w-full bg-surface-primary border border-border-structural rounded-control px-4 py-3 text-body text-text-primary placeholder-text-muted focus:outline-none focus:border-brand focus:ring-1 focus:ring-brand transition-colors"
        :aria-invalid="Boolean(error)"
        :aria-describedby="error ? `${id}-error` : helper ? `${id}-helper` : undefined"
      />
    </slot>
    <span v-if="helper" :id="`${id}-helper`" class="text-xs text-text-muted">{{ helper }}</span>
    <span v-if="error" :id="`${id}-error`" class="text-xs text-status-error" role="alert">{{ error }}</span>
  </div>
</template>