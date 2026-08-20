<script setup lang="ts">
import { onMounted, ref, computed } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useUrlStore } from '../stores/urlStore';
import { useAuditStore } from '../stores/auditStore';
import ScoreHistoryChart from '../components/chart/ScoreHistoryChart.vue';
import StrategyToggle, { type DeviceStrategy } from '../components/ui/StrategyToggle.vue';
import BaseBadge from '../components/ui/BaseBadge.vue';
import { RANGE_OPTIONS, type RangeFilter } from '../utils/dateRange';
import { buildScoreSeries } from '../utils/chartData';
import { formatScore, formatTimestamp } from '../utils/format';
import { PhArrowLeft, PhChartLine } from '@phosphor-icons/vue';

const route = useRoute();
const router = useRouter();
const urlStore = useUrlStore();
const auditStore = useAuditStore();

const urlId = computed(() => route.params.urlId as string);
const range = ref<RangeFilter>('7d');
const strategy = ref<DeviceStrategy>('mobile');

onMounted(async () => {
  await urlStore.fetchUrl(urlId.value);
  await auditStore.fetchAudits(urlId.value);
});

const currentUrl = computed(() => urlStore.currentUrl);
const audits = computed(() => auditStore.audits);
const filteredAudits = computed(() => audits.value.filter((a) => a.strategy === strategy.value || !a.strategy));
const series = computed(() => buildScoreSeries(filteredAudits.value, range.value));

const strategyLabel = (value: string) => (value === 'desktop' ? 'DESKTOP' : 'MOBILE');

const statusBadge = (status: string) => (status === 'done' ? 'COMPLETE' : status.toUpperCase());

const totalAudits = computed(() => filteredAudits.value.length);
const doneAudits = computed(() => filteredAudits.value.filter((a) => a.status === 'done').length);
const avgPerformance = computed(() => {
  const done = filteredAudits.value.filter((a) => a.status === 'done' && a.performance_score !== null);
  if (!done.length) return null;
  return Math.round(done.reduce((sum, a) => sum + (a.performance_score ?? 0), 0) / done.length);
});
</script>

<template>
  <div class="flex flex-col gap-10">
    <!-- Header -->
    <header>
      <button @click="router.push(`/urls/${urlId}`)" class="flex items-center gap-2 text-text-muted hover:text-text-primary text-sm font-medium mb-8 transition-colors">
        <PhArrowLeft class="w-4 h-4" />
        Back to Monitor
      </button>

      <div class="flex flex-col sm:flex-row justify-between items-start sm:items-end gap-6 border-b border-border-structural pb-8">
        <div>
          <h1 class="text-3xl font-medium text-text-primary tracking-tight mb-2">
            <span v-if="currentUrl">{{ currentUrl.label }}</span>
            <span v-else>Audit History</span>
          </h1>
          <p class="text-sm text-text-secondary" v-if="currentUrl">{{ currentUrl.url }}</p>
          <p class="text-sm text-text-muted mt-2 max-w-xl" v-else>Is this website getting better or worse?</p>
        </div>

        <div class="flex items-center gap-3">
          <StrategyToggle v-model="strategy" />
          <button
            v-for="opt in RANGE_OPTIONS"
            :key="opt.value"
            @click="range = opt.value"
            class="px-3 py-1.5 rounded-full text-xs font-mono border transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand/50"
            :class="range === opt.value
              ? 'bg-surface-elevated border-brand text-brand'
              : 'border-border-structural text-text-muted hover:text-text-primary'"
          >
            {{ opt.label }}
          </button>
        </div>
      </div>
    </header>

    <!-- Loading -->
    <div v-if="auditStore.loading && !audits.length" class="flex flex-col gap-6 animate-pulse">
      <div class="h-80 bg-surface-primary rounded-panel"></div>
      <div class="h-64 bg-surface-primary rounded-panel"></div>
    </div>

    <!-- Error -->
    <div v-else-if="auditStore.error" class="border border-status-error/30 rounded-panel bg-status-error/5 p-6">
      <div class="text-status-error font-medium mb-1">Failed to load audit history</div>
      <div class="text-sm text-text-secondary">{{ auditStore.error }}</div>
    </div>

    <!-- Empty -->
    <div v-else-if="!audits.length" class="flex flex-col items-center justify-center py-20 border border-border-structural border-dashed rounded-panel bg-surface-primary">
      <PhChartLine class="w-8 h-8 text-text-muted mb-4" />
      <div class="text-lg font-medium text-text-primary mb-2 tracking-tight">NO AUDITS YET</div>
      <p class="text-text-secondary text-sm max-w-sm text-center mb-6">Run your first audit from the monitor page to establish a baseline.</p>
      <button @click="router.push(`/urls/${urlId}`)" class="text-sm text-brand hover:underline">Back to Monitor →</button>
    </div>

    <!-- Content -->
    <template v-else>
      <!-- Strategy-specific empty state -->
      <div v-if="!filteredAudits.length" class="flex flex-col items-center justify-center py-20 border border-border-structural border-dashed rounded-panel bg-surface-primary">
        <PhChartLine class="w-8 h-8 text-text-muted mb-4" />
        <div class="text-lg font-medium text-text-primary mb-2 tracking-tight">NO {{ strategyLabel(strategy) }} AUDITS</div>
        <p class="text-text-secondary text-sm max-w-sm text-center mb-6">Run a check from the monitor page to capture {{ strategyLabel(strategy).toLowerCase() }} results.</p>
        <button @click="router.push(`/urls/${urlId}`)" class="text-sm text-brand hover:underline">Back to Monitor →</button>
      </div>

      <template v-else>
      <!-- Summary strip -->
      <section class="grid grid-cols-3 gap-6">
        <div class="border border-border-structural rounded-panel bg-surface-primary p-5">
          <div class="text-meta font-mono text-text-muted uppercase tracking-wide mb-2">Total Audits</div>
          <div class="text-3xl font-mono text-text-primary">{{ totalAudits }}</div>
        </div>
        <div class="border border-border-structural rounded-panel bg-surface-primary p-5">
          <div class="text-meta font-mono text-text-muted uppercase tracking-wide mb-2">Completed</div>
          <div class="text-3xl font-mono text-text-primary">{{ doneAudits }}</div>
        </div>
        <div class="border border-border-structural rounded-panel bg-surface-primary p-5">
          <div class="text-meta font-mono text-text-muted uppercase tracking-wide mb-2">Avg Performance</div>
          <div class="text-3xl font-mono" :class="avgPerformance === null ? 'text-text-muted' : 'text-text-primary'">
            {{ avgPerformance ?? '—' }}
          </div>
        </div>
      </section>

      <!-- Score trajectory -->
      <section>
        <h2 class="text-xs font-mono font-medium text-text-secondary uppercase tracking-wider mb-4">Score Trajectory</h2>
        <div class="border border-border-structural rounded-panel bg-surface-primary p-6">
          <ScoreHistoryChart :series="series" />
        </div>
      </section>

      <!-- Runs table -->
      <section>
        <h2 class="text-xs font-mono font-medium text-text-secondary uppercase tracking-wider mb-4">Audit Runs</h2>
        <div class="overflow-x-auto border border-border-structural rounded-panel bg-canvas">
          <table class="w-full text-left text-sm whitespace-nowrap">
            <thead>
              <tr class="border-b border-border-structural bg-surface-primary text-xs font-mono text-text-muted uppercase">
                <th class="px-4 py-3 font-medium">Date</th>
                <th class="px-4 py-3 font-medium">Device</th>
                <th class="px-4 py-3 font-medium">Perf</th>
                <th class="px-4 py-3 font-medium">Acc</th>
                <th class="px-4 py-3 font-medium">BP</th>
                <th class="px-4 py-3 font-medium">SEO</th>
                <th class="px-4 py-3 font-medium">Status</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border-subtle">
              <tr
                v-for="audit in filteredAudits"
                :key="audit.id"
                class="hover:bg-surface-primary/50 transition-colors cursor-pointer"
                @click="router.push(`/audits/${audit.id}`)"
              >
                <td class="px-4 py-3 font-mono text-xs text-text-secondary">
                  {{ formatTimestamp(audit.triggered_at) }}
                </td>
                <td class="px-4 py-3 font-mono text-tech uppercase tracking-wide text-text-muted">
                  {{ strategyLabel(audit.strategy) }}
                </td>
                <td class="px-4 py-3 font-mono text-text-primary">{{ formatScore(audit.performance_score) }}</td>
                <td class="px-4 py-3 font-mono text-text-primary">{{ formatScore(audit.accessibility_score) }}</td>
                <td class="px-4 py-3 font-mono text-text-primary">{{ formatScore(audit.best_practices_score) }}</td>
                <td class="px-4 py-3 font-mono text-text-primary">{{ formatScore(audit.seo_score) }}</td>
                <td class="px-4 py-3">
                  <BaseBadge :status="statusBadge(audit.status)" />
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
      </template>
    </template>
  </div>
</template>
