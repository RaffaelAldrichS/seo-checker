<script setup lang="ts">
import { computed } from 'vue';
import { formatDuration, formatCls } from '../../utils/format';

export interface CvwMetrics {
  lcp: number | null;
  cls: number | null;
  tbt: number | null;
  inp: number | null;
  ttfb: number | null;
  fcp: number | null;
}

const props = defineProps<{ metrics: CvwMetrics }>();

interface MetricDef {
  key: keyof CvwMetrics;
  label: string;
  good: number;
  poor: number;
  format: (v: number | null) => string;
}

const METRICS: MetricDef[] = [
  { key: 'lcp', label: 'LCP', good: 2500, poor: 4000, format: formatDuration },
  { key: 'cls', label: 'CLS', good: 0.1, poor: 0.25, format: formatCls },
  { key: 'inp', label: 'INP', good: 200, poor: 500, format: formatDuration },
  { key: 'tbt', label: 'TBT', good: 200, poor: 600, format: formatDuration },
  { key: 'ttfb', label: 'TTFB', good: 800, poor: 1800, format: formatDuration },
  { key: 'fcp', label: 'FCP', good: 1800, poor: 3000, format: formatDuration },
];

const rows = computed(() =>
  METRICS.map((m) => {
    const value = props.metrics[m.key];
    const status = value === null ? 'missing' : value <= m.good ? 'good' : value <= m.poor ? 'warning' : 'error';
    const barPct = value === null ? 0 : Math.min(100, (value / m.good) * 100);
    const poorPct = Math.min(100, (m.poor / m.good) * 100);
    return { ...m, value, status, barPct, poorPct };
  }),
);

const barColor: Record<string, string> = {
  good: 'bg-status-good',
  warning: 'bg-status-warning',
  error: 'bg-status-error',
  missing: 'bg-surface-elevated',
};

const textColor: Record<string, string> = {
  good: 'text-status-good',
  warning: 'text-status-warning',
  error: 'text-status-error',
  missing: 'text-text-muted',
};

const STATUS_WORD: Record<string, string> = {
  good: 'good',
  warning: 'watch',
  error: 'poor',
  missing: 'pending',
};

const summary = computed(() =>
  rows.value
    .map((r) => `${r.label} ${r.format(r.value)} (${STATUS_WORD[r.status]})`)
    .join('. '),
);
</script>

<template>
  <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-x-10 gap-y-8 p-8 border border-border-structural rounded-panel bg-surface-primary" role="img" :aria-label="`Core Web Vitals. ${summary}`">
    <div v-for="row in rows" :key="row.key" class="flex flex-col gap-2 min-w-0">
      <div class="flex items-baseline justify-between gap-3">
        <span class="text-xs font-mono text-text-muted uppercase tracking-wide">{{ row.label }}</span>
        <span class="text-xl font-mono leading-none" :class="textColor[row.status]">{{ row.format(row.value) }}</span>
      </div>
      <div class="relative h-1 bg-surface-elevated rounded-full overflow-hidden">
        <div class="absolute top-0 left-0 h-full rounded-full transition-[width] duration-(--duration-chart) ease-out" :class="barColor[row.status]" :style="{ width: `${row.barPct}%` }"></div>
        <div class="absolute top-0 w-px h-full bg-border-structural" :style="{ left: `${row.poorPct}%` }" title="Poor threshold"></div>
      </div>
      <span class="text-tech font-mono text-text-muted/70">
        {{ row.value === null ? '—' : `target ${row.format(row.good)}` }}
      </span>
    </div>
  </div>
</template>
