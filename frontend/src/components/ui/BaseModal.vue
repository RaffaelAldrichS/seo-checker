<script setup lang="ts">
import { PhX } from '@phosphor-icons/vue';

defineProps<{
  show: boolean;
}>();

const emit = defineEmits(['close']);
</script>

<template>
  <Transition
    enter-active-class="transition-opacity duration-(--duration-page) ease-out"
    enter-from-class="opacity-0"
    enter-to-class="opacity-100"
    leave-active-class="transition-opacity duration-(--duration-fast) ease-in"
    leave-from-class="opacity-100"
    leave-to-class="opacity-0"
  >
    <div v-if="show" class="modal-scrim fixed inset-0 z-(--z-modal) flex items-center justify-center bg-canvas/80 backdrop-blur-sm" @click.self="emit('close')">
      <Transition
        enter-active-class="transition-all duration-(--duration-page) ease-out"
        enter-from-class="opacity-0 scale-95"
        enter-to-class="opacity-100 scale-100"
        leave-active-class="transition-all duration-(--duration-fast) ease-in"
        leave-from-class="opacity-100 scale-100"
        leave-to-class="opacity-0 scale-95"
      >
        <div class="relative w-full max-w-md bg-surface-elevated border border-border-structural rounded-panel shadow-modal m-4">
          <div class="p-8">
            <header v-if="$slots.header" class="mb-6">
              <slot name="header"></slot>
            </header>
            
            <main>
              <slot></slot>
            </main>
            
            <footer v-if="$slots.footer" class="mt-8 flex justify-end gap-3">
              <slot name="footer"></slot>
            </footer>
          </div>
          <button @click="emit('close')" class="absolute top-4 right-4 p-2 text-text-muted hover:text-text-primary rounded-full transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand/50">
            <PhX class="w-5 h-5" />
          </button>
        </div>
      </Transition>
    </div>
  </Transition>
</template>

<style>
@media (prefers-reduced-motion: reduce) {
  .modal-scrim,
  .modal-scrim > * {
    transition: none !important;
  }
}

@media (prefers-reduced-transparency: reduce) {
  .modal-scrim {
    backdrop-filter: none !important;
  }
}
</style>
