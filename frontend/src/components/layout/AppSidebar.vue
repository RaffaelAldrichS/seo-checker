<script setup lang="ts">
import { computed } from 'vue';
import { useRoute } from 'vue-router';
import { 
  PhChartLineUp, 
  PhListMagnifyingGlass, 
  PhPulse, 
  PhGear, 
  PhGlobe 
} from '@phosphor-icons/vue';

const route = useRoute();

const navItems = [
  { name: 'Overview', path: '/', icon: PhChartLineUp },
  { name: 'Monitors', path: '/', icon: PhListMagnifyingGlass },
  { name: 'Activity', path: '#', icon: PhPulse },
  { name: 'Settings', path: '#', icon: PhGear },
];

const isActive = (path: string) => {
  if (path === '/') return route.path === '/';
  if (path === '#') return false;
  return route.path.startsWith(path);
};
</script>

<template>
  <aside class="hidden md:flex flex-col w-[236px] bg-canvas border-r border-border-structural shrink-0 h-screen sticky top-0">
    <div class="px-6 py-8">
      <div class="flex items-center gap-2 text-text-primary font-mono tracking-wider font-semibold text-lg mb-10 uppercase">
        <PhGlobe class="w-5 h-5 text-brand" weight="bold" />
        BASELINE
      </div>

      <nav class="flex flex-col gap-1">
        <RouterLink 
          v-for="item in navItems" 
          :key="item.name"
          :to="item.path"
          :class="[
            'flex items-center gap-3 px-3 py-2 rounded-lg text-sm transition-all duration-200',
            isActive(item.path) 
              ? 'bg-surface-secondary text-brand font-medium' 
              : 'text-text-secondary hover:text-text-primary hover:bg-surface-primary'
          ]"
        >
          <component :is="item.icon" class="w-4 h-4" :weight="isActive(item.path) ? 'bold' : 'regular'" />
          {{ item.name }}
        </RouterLink>
      </nav>
    </div>

    <div class="mt-auto p-6">
      <div class="pt-4 border-t border-border-subtle">
        <div class="flex items-center gap-2 mb-4">
          <div class="w-2 h-2 rounded-full bg-brand"></div>
          <span class="text-xs font-mono text-text-muted">SYSTEM OPERATIONAL</span>
        </div>
        
        <div class="flex items-center gap-3">
          <div class="w-8 h-8 rounded-full bg-surface-elevated flex items-center justify-center text-text-secondary">
            A
          </div>
          <div class="flex flex-col">
            <span class="text-xs font-medium text-text-primary">Admin</span>
            <span class="text-[10px] text-text-muted">owner@baseline.dev</span>
          </div>
        </div>
      </div>
    </div>
  </aside>

  <!-- Mobile Top Nav -->
  <header class="md:hidden flex items-center justify-between p-4 bg-canvas border-b border-border-structural">
    <div class="flex items-center gap-2 text-text-primary font-mono font-semibold">
      <PhGlobe class="w-5 h-5 text-brand" />
      BASELINE
    </div>
    <!-- Simple mobile menu stub -->
    <nav class="flex gap-4">
      <RouterLink to="/" class="text-text-secondary text-sm">Overview</RouterLink>
      <RouterLink to="/urls/new" class="text-text-secondary text-sm">New</RouterLink>
    </nav>
  </header>
</template>
