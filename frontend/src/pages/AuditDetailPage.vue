<script setup lang="ts">
import { onMounted, onUnmounted, computed, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useAuditStore } from '../stores/auditStore';
import { formatTimestamp } from '../utils/format';
import ScoreDisplay from '../components/score/ScoreDisplay.vue';
import AuditProgress from '../components/audit/AuditProgress.vue';
import CoreWebVitalsChart, { type CvwMetrics } from '../components/chart/CoreWebVitalsChart.vue';
import OpportunityExplorer from '../components/audit/OpportunityExplorer.vue';
import BaseButton from '../components/ui/BaseButton.vue';
import { PhArrowLeft, PhCode } from '@phosphor-icons/vue';

const route = useRoute();
const router = useRouter();
const auditStore = useAuditStore();

const auditId = computed(() => route.params.auditId as string);

onMounted(async () => {
  await auditStore.fetchAudit(auditId.value);
});

onUnmounted(() => {
  auditStore.stopAllPolling();
});

const audit = computed(() => auditStore.currentAudit);
const showRawJson = ref(false);

watch(audit, (a) => {
  if (a && (a.status === 'pending' || a.status === 'running')) {
    auditStore.startPolling(a.id, () => auditStore.fetchAudit(a.id));
  }
}, { immediate: true });

const isRunning = computed(() => audit.value?.status === 'pending' || audit.value?.status === 'running');

const headerId = computed(() => (audit.value ? audit.value.id.slice(0, 4).toUpperCase() : '····'));
const headerStrategy = computed(() => (audit.value ? (audit.value.strategy === 'desktop' ? 'DESKTOP' : 'MOBILE') : ''));
const headerDate = computed(() =>
  audit.value ? formatTimestamp(audit.value.triggered_at, true).toUpperCase() : '',
);

const cwvMetrics = computed<CvwMetrics>(() => ({
  lcp: audit.value?.lcp ?? null,
  cls: audit.value?.cls ?? null,
  tbt: audit.value?.tbt ?? null,
  inp: audit.value?.inp ?? null,
  ttfb: audit.value?.ttfb ?? null,
  fcp: audit.value?.fcp ?? null,
}));

const hasRawJson = computed(() => Boolean(audit.value?.raw_json));

const handleRetry = async () => {
  if (!audit.value) return;
  const strategy = audit.value.strategy ?? 'mobile';
  try {
    const next = await auditStore.triggerAudit(audit.value.url_id);
    const retried = next.find((r) => r.strategy === strategy) ?? next[0];
    if (retried) router.replace(`/audits/${retried.id}`);
  } catch (e) {
    console.error(e);
  }
};
</script>

<template>
  <div class="flex flex-col gap-10">
    <!-- Header -->
    <header>
      <button @click="router.back()" class="flex items-center gap-2 text-text-muted hover:text-text-primary text-sm font-medium mb-8 transition-colors">
        <PhArrowLeft class="w-4 h-4" />
        Back
      </button>

      <div class="border-b border-border-structural pb-8">
        <h1 class="text-2xl md:text-3xl font-mono font-medium text-text-primary tracking-tight">
          AUDIT #{{ headerId }} <span class="inline-block align-middle text-xs border border-border-structural rounded-control px-2 py-0.5 text-text-muted font-mono ml-2">{{ headerStrategy }}</span><span v-if="headerDate"> · {{ headerDate }}</span>
        </h1>
      </div>
    </header>

    <!-- Loading -->
    <div v-if="auditStore.loading && !audit" class="flex flex-col gap-6 animate-pulse">
      <div class="h-40 bg-surface-primary rounded-panel"></div>
      <div class="h-64 bg-surface-primary rounded-panel"></div>
    </div>

    <!-- Error -->
    <div v-else-if="auditStore.error" class="border border-status-error/30 rounded-panel bg-status-error/5 p-6">
      <div class="text-status-error font-medium mb-1">Failed to load audit</div>
      <div class="text-sm text-text-secondary">{{ auditStore.error }}</div>
    </div>

    <!-- In-progress / failed -->
    <div v-else-if="audit && (isRunning || audit.status === 'failed')">
      <div class="border border-border-structural rounded-panel bg-surface-primary py-12 px-6">
        <AuditProgress :status="audit.status" @retry="handleRetry" />
      </div>
    </div>

    <!-- Done -->
    <template v-else-if="audit">
      <!-- Scores -->
      <section>
        <h2 class="text-xs font-mono font-medium text-text-secondary uppercase tracking-wider">Category Scores</h2>
        <div class="flex items-center gap-3 mb-6">
          <span class="text-xs font-mono text-status-good uppercase tracking-wide">Audit Complete</span>
        </div>
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6">
          <div class="border border-border-structural rounded-panel bg-surface-primary p-6">
            <ScoreDisplay :score="audit.performance_score" label="Performance" />
          </div>
          <div class="border border-border-structural rounded-panel bg-surface-primary p-6">
            <ScoreDisplay :score="audit.accessibility_score" label="Accessibility" />
          </div>
          <div class="border border-border-structural rounded-panel bg-surface-primary p-6">
            <ScoreDisplay :score="audit.best_practices_score" label="Best Practices" />
          </div>
          <div class="border border-border-structural rounded-panel bg-surface-primary p-6">
            <ScoreDisplay :score="audit.seo_score" label="SEO" />
          </div>
        </div>
      </section>

      <!-- Core Web Vitals -->
      <section>
        <h2 class="text-xs font-mono font-medium text-text-secondary uppercase tracking-wider mb-6">Core Web Vitals</h2>
        <CoreWebVitalsChart :metrics="cwvMetrics" />
      </section>

      <!-- Opportunities -->
      <section v-if="hasRawJson">
        <OpportunityExplorer :raw-json="audit.raw_json" />
      </section>

      <!-- Raw JSON (progressive disclosure) -->
      <section v-if="hasRawJson">
        <button
          @click="showRawJson = !showRawJson"
          class="flex items-center gap-2 text-xs font-mono text-text-muted hover:text-text-primary uppercase tracking-wide transition-colors"
        >
          <PhCode class="w-4 h-4" />
          {{ showRawJson ? 'Hide Raw JSON' : 'View Raw JSON' }}
        </button>
        <pre
          v-if="showRawJson"
          class="mt-4 p-4 bg-canvas border border-border-structural rounded-control text-xs font-mono text-text-secondary overflow-auto max-h-96 leading-relaxed"
        >{{ JSON.stringify(audit.raw_json, null, 2) }}</pre>
      </section>
    </template>
  </div>
</template>
