<script setup lang="ts">
import { computed } from 'vue';
import { useRoute } from 'vue-router';
import {
  PhChartLineUp,
  PhListMagnifyingGlass,
  PhPulse,
  PhGear,
  PhGlobe,
  PhPlus,
} from '@phosphor-icons/vue';

const route = useRoute();

const navItems = [
  { name: 'Overview', path: '/', icon: PhChartLineUp },
  { name: 'Monitors', path: '#', icon: PhListMagnifyingGlass },
  { name: 'Activity', path: '#', icon: PhPulse },
  { name: 'Settings', path: '#', icon: PhGear },
];

const activeNav = computed(() => navItems.findIndex((item) => isActive(item.path)));

function isActive(path: string): boolean {
  if (path === '#') return false;
  if (path === '/') return route.path === '/';
  return route.path.startsWith(path);
}

const mobileNav = computed(() => navItems.filter((item) => item.path !== '#'));
</script>

<template>
  <aside class="hidden md:flex flex-col w-[236px] bg-canvas border-r border-border-structural shrink-0 h-dvh sticky top-0">
    <div class="px-6 py-8">
      <RouterLink to="/" class="flex items-center gap-2 text-text-primary font-mono tracking-wider font-semibold text-lg mb-10 uppercase hover:opacity-90 transition-opacity">
        <PhGlobe class="w-5 h-5 text-brand" weight="bold" />
        BASELINE
      </RouterLink>

      <nav class="flex flex-col gap-1" aria-label="Main navigation">
        <RouterLink
          v-for="(item, i) in navItems"
          :key="item.name"
          :to="item.path === '#' ? '' : item.path"
          :class="[
            'relative flex items-center gap-3 px-3 py-2 rounded-control text-sm transition duration-(--duration-fast) focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand/50 focus-visible:ring-offset-1 focus-visible:ring-offset-canvas',
            i === activeNav
              ? 'bg-surface-secondary text-brand font-medium'
              : item.path === '#'
                ? 'text-text-muted opacity-50 cursor-not-allowed'
                : 'text-text-secondary hover:text-text-primary hover:bg-surface-primary'
          ]"
          :disabled="item.path === '#'"
          :aria-disabled="item.path === '#' ? 'true' : undefined"
          @click="item.path === '#' ? $event.preventDefault() : null"
        >
          <span
            v-if="i === activeNav"
            class="absolute left-0 h-4 w-0.5 rounded-full bg-brand"
            aria-hidden="true"
          ></span>
          <component :is="item.icon" class="w-4 h-4" :weight="i === activeNav ? 'bold' : 'regular'" />
          {{ item.name }}
          <span v-if="item.path === '#'" class="ml-auto text-tech font-mono border border-border-structural px-1.5 rounded-control text-text-muted">SOON</span>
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
            <span class="text-tech text-text-muted">owner@baseline.dev</span>
          </div>
        </div>
      </div>
    </div>
  </aside>

  <!-- Mobile top nav -->
  <header class="md:hidden sticky top-0 z-(--z-sticky) flex flex-col bg-canvas border-b border-border-structural">
    <div class="flex items-center justify-between p-page-mobile">
      <RouterLink to="/" class="flex items-center gap-2 text-text-primary font-mono font-semibold">
        <PhGlobe class="w-5 h-5 text-brand" />
        BASELINE
      </RouterLink>
      <RouterLink
        to="/urls/new"
        class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-control bg-brand text-canvas text-xs font-semibold"
      >
        <PhPlus class="w-3.5 h-3.5" weight="bold" />
        Add Monitor
      </RouterLink>
    </div>
    <nav class="flex gap-1 px-3 pb-3" aria-label="Mobile navigation">
      <RouterLink
        v-for="item in mobileNav"
        :key="item.name"
        :to="item.path"
        class="flex items-center gap-1.5 px-2.5 py-1.5 rounded-control text-xs font-mono focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand/50"
        :class="route.path === item.path ? 'text-brand bg-surface-secondary' : 'text-text-secondary hover:text-text-primary'"
      >
        <component :is="item.icon" class="w-3.5 h-3.5" />
        {{ item.name }}
      </RouterLink>
    </nav>
  </header>
</template>