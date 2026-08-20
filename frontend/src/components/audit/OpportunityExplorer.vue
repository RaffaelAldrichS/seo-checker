<script setup lang="ts">
import { computed } from 'vue';
import { PhLightning } from '@phosphor-icons/vue';

const props = defineProps<{ rawJson: any }>();

interface Opportunity {
  id: string;
  title: string;
  description: string;
  displayValue?: string;
  savingsMs: number;
}

const opportunities = computed<Opportunity[]>(() => {
  if (!props.rawJson?.lighthouseResult?.audits) return [];
  
  const audits = props.rawJson.lighthouseResult.audits;
  const opps: Opportunity[] = [];

  for (const key in audits) {
    const audit = audits[key];
    // Lighthouse marks performance opportunities with type = 'opportunity' OR
    // they often have overallSavingsMs > 0.
    if (
      audit.details?.type === 'opportunity' ||
      (audit.score !== null && audit.score < 1 && audit.details?.overallSavingsMs > 0)
    ) {
      if (audit.details?.overallSavingsMs > 0) {
        opps.push({
          id: audit.id,
          title: audit.title,
          description: audit.description?.replace(/\[(.*?)\]\(.*?\)/g, '$1'), // Strip markdown links roughly
          displayValue: audit.displayValue,
          savingsMs: audit.details.overallSavingsMs,
        });
      }
    }
  }

  // Sort by highest potential savings first
  return opps.sort((a, b) => b.savingsMs - a.savingsMs).slice(0, 5); // top 5
});
</script>

<template>
  <div v-if="opportunities.length > 0" class="border border-border-structural rounded-panel bg-surface-primary p-6">
    <div class="flex items-center gap-2 mb-6">
      <PhLightning class="w-5 h-5 text-status-warning" weight="fill" />
      <h2 class="text-sm font-mono font-medium text-text-primary uppercase tracking-wider">Opportunities</h2>
    </div>

    <div class="flex flex-col gap-4">
      <div v-for="opp in opportunities" :key="opp.id" class="flex flex-col sm:flex-row sm:items-start justify-between gap-4 p-4 border border-border-subtle rounded-control bg-canvas">
        <div class="flex-1">
          <h3 class="text-sm font-medium text-text-primary mb-1">{{ opp.title }}</h3>
          <p class="text-xs text-text-secondary leading-relaxed max-w-3xl">{{ opp.description }}</p>
        </div>
        <div v-if="opp.displayValue" class="shrink-0 flex items-center justify-end sm:justify-start">
          <span class="text-tech font-mono font-medium text-status-warning bg-status-warning/10 px-2 py-1 rounded-control">
            {{ opp.displayValue }}
          </span>
        </div>
      </div>
    </div>
  </div>
</template>