<script setup lang="ts">
import { onMounted, onUnmounted, computed, ref } from 'vue';
import { useRouter } from 'vue-router';
import { useUrlStore } from '../stores/urlStore';
import { useAuditStore } from '../stores/auditStore';
import BaseButton from '../components/ui/BaseButton.vue';
import BaseBadge from '../components/ui/BaseBadge.vue';
import ScoreDisplay from '../components/score/ScoreDisplay.vue';
import TrajectoryChart from '../components/score/TrajectoryChart.vue';
import ScoreHistoryChart from '../components/chart/ScoreHistoryChart.vue';
import CoreWebVitalsChart, { type CvwMetrics } from '../components/chart/CoreWebVitalsChart.vue';
import { RANGE_OPTIONS, type RangeFilter } from '../utils/dateRange';
import { SCORE_CATEGORIES, buildScoreSeries, type ScoreKey } from '../utils/chartData';
import { PhClock, PhPlus, PhChartLine } from '@phosphor-icons/vue';
import { formatScore, formatRelative, formatPercent } from '../utils/format';
import { scoreStatus } from '../utils/score';
import type { AuditRun } from '../types';

const router = useRouter();
const urlStore = useUrlStore();
const auditStore = useAuditStore();

const triggerError = ref('');
const runningUrlIds = ref(new Set<string>());
const driftRuns = ref<AuditRun[]>([]);

onMounted(async () => {
  await urlStore.fetchUrls();
  if (urlStore.urls.length) await refreshDrift();
});

onUnmounted(() => {
  auditStore.stopAllPolling();
});

async function refreshDrift() {
  try {
    driftRuns.value = await auditStore.fetchHistoryBatch(urlStore.urls.map((u) => u.id));
  } catch {
    // Non-critical: delta/trajectory show "—" when history is unavailable.
    driftRuns.value = [];
  }
}

const handleCheckNow = async (urlId: string) => {
  runningUrlIds.value.add(urlId);
  try {
    const audits = await auditStore.triggerAudit(urlId);
    triggerError.value = '';
    let completedCount = 0;
    audits.forEach((audit) => {
      auditStore.startPolling(audit.id, () => {
        completedCount++;
        if (completedCount === audits.length) {
          urlStore.fetchUrls();
          refreshDrift();
          runningUrlIds.value.delete(urlId);
        }
      });
    });
  } catch (err: any) {
    runningUrlIds.value.delete(urlId);
    triggerError.value = err?.response?.data?.error || 'Failed to trigger audit';
  }
};

const currentRuns = computed(() =>
  urlStore.urls
    .map((u) => u.audit_runs?.[0])
    .filter((r): r is AuditRun => Boolean(r)),
);

function avg(vals: (number | null | undefined)[]): number | null {
  const nums = vals.filter((v): v is number => v !== null && v !== undefined);
  if (!nums.length) return null;
  return Math.round(nums.reduce((a, b) => a + b, 0) / nums.length);
}

const aggregateScore = computed(() => {
  if (!currentRuns.value.length) return null;
  // A score of 0 is a legitimate Lighthouse result (total failure), not
  // "missing" data — keep it in the average. Only null scores are excluded.
  return avg(currentRuns.value.map((r) => r.performance_score));
});

const categoryScores = computed(() => ({
  performance: avg(currentRuns.value.map((r) => r.performance_score)),
  accessibility: avg(currentRuns.value.map((r) => r.accessibility_score)),
  bestPractices: avg(currentRuns.value.map((r) => r.best_practices_score)),
  seo: avg(currentRuns.value.map((r) => r.seo_score)),
}));

const meanMetric = (key: keyof CvwMetrics): number | null => {
  const vals = currentRuns.value.map((r) => r[key]).filter((v): v is number => v !== null && v !== undefined);
  if (!vals.length) return null;
  return vals.reduce((a, b) => a + b, 0) / vals.length;
};

const cwvMetrics = computed<CvwMetrics>(() => ({
  lcp: meanMetric('lcp'),
  cls: meanMetric('cls'),
  tbt: meanMetric('tbt'),
  inp: meanMetric('inp'),
  ttfb: meanMetric('ttfb'),
  fcp: meanMetric('fcp'),
}));

const hasCwv = computed(() => Object.values(cwvMetrics.value).some((v) => v !== null));

// Baseline vs 7-day drift: baseline = avg performance of runs older than 7 days.
const SEVEN_DAYS_MS = 7 * 24 * 60 * 60 * 1000;
const deltaPercent = computed(() => {
  if (aggregateScore.value === null) return null;
  const cutoff = Date.now() - SEVEN_DAYS_MS;
  const mobile = driftRuns.value.filter((r) => r.strategy === 'mobile' && r.status === 'done');
  const baseline = avg(mobile.filter((r) => new Date(r.triggered_at).getTime() < cutoff).map((r) => r.performance_score));
  if (baseline === null || baseline === 0) return null;
  return ((aggregateScore.value - baseline) / baseline) * 100;
});

// Mini trajectory: per-day average of all mobile done runs.
const trendPoints = computed(() => {
  const mobile = driftRuns.value.filter((r) => r.strategy === 'mobile' && r.status === 'done');
  const buckets = new Map<string, { sum: number; count: number; t: number }>();
  mobile.forEach((r) => {
    const d = new Date(r.triggered_at);
    const key = d.toDateString();
    const v = r.performance_score;
    if (v === null || v === undefined) return;
    const b = buckets.get(key) ?? { sum: 0, count: 0, t: d.getTime() };
    b.sum += v;
    b.count += 1;
    buckets.set(key, b);
  });
  return [...buckets.values()]
    .sort((a, b) => a.t - b.t)
    .map((b) => ({ t: b.t, v: b.sum / b.count }));
});

// Performance over time (#7.3): all mobile done runs across monitors.
const activeMetric = ref<ScoreKey>('performance_score');
const activeRange = ref<RangeFilter>('7d');
const historySeries = computed(() =>
  buildScoreSeries(
    driftRuns.value.filter((r) => r.strategy === 'mobile'),
    activeRange.value,
  ),
);
</script>

<template>
  <div class="flex flex-col gap-10">
    <header class="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
      <div>
        <h1 class="text-3xl sm:text-4xl font-sans font-medium text-text-primary tracking-tight">Overview</h1>
        <p class="text-text-secondary mt-1 text-sm">Monitor your websites and track performance over time.</p>
      </div>
      <BaseButton variant="primary" @click="router.push('/urls/new')">
        <PhPlus weight="bold" class="w-4 h-4" />
        Add Monitor
      </BaseButton>
    </header>

    <div v-if="urlStore.loading && !urlStore.urls.length" class="flex flex-col gap-4 animate-pulse">
      <div class="h-32 bg-surface-primary rounded-panel"></div>
      <div class="h-64 bg-surface-primary rounded-panel"></div>
    </div>

    <div v-else-if="urlStore.error" class="border border-status-error/30 rounded-panel bg-status-error/5 p-6">
      <div class="text-status-error font-medium mb-1">Failed to load monitors</div>
      <div class="text-sm text-text-secondary mb-4">{{ urlStore.error }}</div>
      <BaseButton variant="secondary" @click="urlStore.fetchUrls()">Retry</BaseButton>
    </div>

    <div v-else-if="!urlStore.urls.length" class="flex flex-col items-center justify-center py-20 border border-border-structural border-dashed rounded-panel bg-surface-primary">
      <div class="text-lg font-medium text-text-primary mb-2 tracking-tight">NO MONITORS YET</div>
      <p class="text-text-secondary text-sm mb-6 max-w-sm text-center">Add your first website to establish a performance baseline.</p>
      <BaseButton variant="primary" @click="router.push('/urls/new')">
        <PhPlus weight="bold" class="w-4 h-4" />
        Add Monitor
      </BaseButton>
    </div>

    <template v-else>
      <div v-if="triggerError" class="mb-6 border border-status-error/30 rounded-panel bg-status-error/5 px-4 py-3 text-sm text-status-error">
        {{ triggerError }}
      </div>

      <section v-if="aggregateScore !== null" class="border border-border-structural rounded-panel bg-surface-primary p-6 md:p-8 relative overflow-hidden">
        <div class="absolute right-0 top-0 w-64 h-full bg-gradient-to-l from-brand/5 to-transparent pointer-events-none" aria-hidden="true"></div>
        <h2 class="text-xs font-mono font-medium text-text-secondary mb-4 uppercase tracking-wider">Site Health</h2>
        <div class="flex items-end justify-between gap-6">
          <div class="flex items-end gap-6">
            <div class="text-display font-mono font-medium text-text-primary leading-none">{{ aggregateScore }}</div>
            <div class="flex flex-col gap-1 pb-2">
              <BaseBadge :status="scoreStatus(aggregateScore)" />
              <span v-if="deltaPercent !== null" class="text-xs font-mono" :class="deltaPercent >= 0 ? 'text-status-good' : 'text-status-error'">
                {{ formatPercent(deltaPercent) }} vs 7 days
              </span>
              <span v-else class="text-xs font-mono text-text-muted">7-day delta: —</span>
            </div>
          </div>
          <div class="hidden sm:block">
            <TrajectoryChart :points="trendPoints" />
          </div>
        </div>
      </section>

      <section>
        <h2 class="text-xs font-mono font-medium text-text-secondary uppercase tracking-wider mb-6">Four Lighthouse Scores</h2>
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6">
          <div class="border border-border-structural rounded-panel bg-surface-primary p-6">
            <ScoreDisplay :score="categoryScores.performance" label="Performance" />
          </div>
          <div class="border border-border-structural rounded-panel bg-surface-primary p-6">
            <ScoreDisplay :score="categoryScores.accessibility" label="Accessibility" />
          </div>
          <div class="border border-border-structural rounded-panel bg-surface-primary p-6">
            <ScoreDisplay :score="categoryScores.bestPractices" label="Best Practices" />
          </div>
          <div class="border border-border-structural rounded-panel bg-surface-primary p-6">
            <ScoreDisplay :score="categoryScores.seo" label="SEO" />
          </div>
        </div>
      </section>

      <section>
        <div class="flex flex-col lg:flex-row lg:items-center justify-between gap-3 mb-6">
          <h2 class="text-xs font-mono font-medium text-text-secondary uppercase tracking-wider">Performance Over Time</h2>
          <div class="flex items-center gap-3">
            <select
              v-model="activeMetric"
              class="bg-surface-elevated border border-border-structural rounded-control px-2.5 py-1.5 text-xs font-mono text-text-primary focus:outline-none focus:border-brand"
              aria-label="Metric"
            >
              <option v-for="cat in SCORE_CATEGORIES" :key="cat.key" :value="cat.key">{{ cat.label }}</option>
            </select>
            <div class="flex items-center gap-1" role="group" aria-label="Range">
              <button
                v-for="opt in RANGE_OPTIONS"
                :key="opt.value"
                type="button"
                @click="activeRange = opt.value"
                class="px-3 py-1.5 rounded-full text-xs font-mono border transition-colors duration-(--duration-fast) focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand/50"
                :class="activeRange === opt.value
                  ? 'bg-surface-elevated border-brand text-brand'
                  : 'border-border-structural text-text-muted hover:text-text-primary'"
              >
                {{ opt.label }}
              </button>
            </div>
          </div>
        </div>
        <div class="border border-border-structural rounded-panel bg-surface-primary p-6">
          <ScoreHistoryChart :series="historySeries" :emphasis="activeMetric" />
        </div>
      </section>

      <section v-if="hasCwv">
        <h2 class="text-xs font-mono font-medium text-text-secondary uppercase tracking-wider mb-6">Core Web Vitals</h2>
        <CoreWebVitalsChart :metrics="cwvMetrics" />
      </section>

      <section>
        <div class="flex items-center justify-between mb-4">
          <h2 class="text-sm font-mono font-medium text-text-primary uppercase tracking-wider">Monitored Sites</h2>
        </div>

        <div class="overflow-x-auto border border-border-structural rounded-panel bg-canvas">
          <table class="w-full text-left text-sm whitespace-nowrap">
            <thead>
              <tr class="border-b border-border-structural bg-surface-primary text-xs font-mono text-text-muted uppercase">
                <th class="px-4 py-3 font-medium">Site</th>
                <th class="px-4 py-3 font-medium">Health</th>
                <th class="px-4 py-3 font-medium">Performance</th>
                <th class="px-4 py-3 font-medium">Last Checked</th>
                <th class="px-4 py-3 font-medium">Status</th>
                <th class="px-4 py-3 font-medium text-right">Actions</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border-subtle">
              <tr
                v-for="url in urlStore.urls"
                :key="url.id"
                class="hover:bg-surface-primary/50 transition-colors group cursor-pointer"
                @click="router.push(`/urls/${url.id}`)"
              >
                <td class="px-4 py-4">
                  <div class="font-medium text-text-primary">{{ url.label }}</div>
                  <div class="text-xs text-text-muted mt-0.5">{{ url.url }}</div>
                </td>
                <td class="px-4 py-4">
                  <BaseBadge :status="runningUrlIds.has(url.id) ? 'PENDING' : scoreStatus(url.audit_runs?.[0]?.performance_score ?? null)" />
                </td>
                <td class="px-4 py-4">
                  <span class="font-mono text-text-primary">{{ runningUrlIds.has(url.id) ? '—' : formatScore(url.audit_runs?.[0]?.performance_score ?? null) }}</span>
                </td>
                <td class="px-4 py-4">
                  <div class="flex items-center gap-1.5 text-text-secondary text-xs">
                    <PhClock class="w-3.5 h-3.5" />
                    {{ runningUrlIds.has(url.id) ? 'Audit running...' : (url.last_audit_at ? formatRelative(url.last_audit_at) : 'Never') }}
                  </div>
                </td>
                <td class="px-4 py-4">
                  <span class="inline-flex items-center gap-1.5 text-xs text-text-secondary">
                    <span class="w-1.5 h-1.5 rounded-full" :class="url.is_active ? 'bg-brand' : 'bg-text-muted'"></span>
                    {{ runningUrlIds.has(url.id) ? 'Running' : (url.is_active ? 'Active' : 'Inactive') }}
                  </span>
                </td>
                <td class="px-4 py-4 text-right">
                  <div class="flex items-center justify-end gap-2" @click.stop>
                    <BaseButton
                      variant="secondary"
                      size="sm"
                      :disabled="runningUrlIds.has(url.id)"
                      @click="handleCheckNow(url.id)"
                    >
                      {{ runningUrlIds.has(url.id) ? 'Auditing...' : 'Check Now' }}
                    </BaseButton>
                    <BaseButton variant="secondary" size="sm" @click="router.push(`/urls/${url.id}/history`)">
                      <PhChartLine class="w-3.5 h-3.5" />
                      History
                    </BaseButton>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </template>
  </div>
</template>