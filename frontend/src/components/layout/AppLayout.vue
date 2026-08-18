<script setup lang="ts">
import AppSidebar from './AppSidebar.vue';
</script>

<template>
  <div class="flex flex-col md:flex-row min-h-screen bg-canvas">
    <AppSidebar />
    <main class="flex-1 w-full max-w-full min-w-0 md:p-8 p-4">
      <slot />
    </main>
  </div>
</template>
