<script setup lang="ts">
import { onMounted, ref, computed } from 'vue';
import { useRouter } from 'vue-router';
import { useAuditStore } from '../stores/auditStore';
import BaseBadge from '../components/ui/BaseBadge.vue';
import { PhPulse, PhArrowRight } from '@phosphor-icons/vue';
import { formatScore, formatTimestamp } from '../utils/format';

const router = useRouter();
const auditStore = useAuditStore();

const statusFilter = ref<'all' | 'done' | 'failed' | 'running' | 'pending'>('all');
const strategyFilter = ref<'all' | 'mobile' | 'desktop'>('all');

onMounted(() => {
  auditStore.fetchGlobalAudits(100, 0);
});

const filtered = computed(() =>
  auditStore.audits.filter((a) => {
    const matchStatus = statusFilter.value === 'all' || a.status === statusFilter.value;
    const matchStrategy = strategyFilter.value === 'all' || a.strategy === strategyFilter.value;
    return matchStatus && matchStrategy;
  })
);

const strategyLabel = (value: string) => (value === 'desktop' ? 'DESKTOP' : 'MOBILE');
const statusBadge = (status: string) => (status === 'done' ? 'COMPLETE' : status.toUpperCase());
</script>

<template>
  <div class="flex flex-col gap-10">
    <header class="border-b border-border-structural pb-8">
      <h1 class="text-3xl font-medium text-text-primary tracking-tight mb-2">Activity</h1>
      <p class="text-sm text-text-secondary">Every audit run across all monitors — newest first.</p>
    </header>

    <!-- Filters -->
    <div class="flex flex-col sm:flex-row gap-4 items-start sm:items-center justify-between">
      <div class="flex items-center gap-1">
        <button
          v-for="opt in (['all', 'done', 'failed', 'running', 'pending'] as const)"
          :key="opt"
          @click="statusFilter = opt"
          class="px-3 py-1.5 rounded-full text-xs font-mono border transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand/50"
          :class="statusFilter === opt
            ? 'bg-surface-elevated border-brand text-brand'
            : 'border-border-structural text-text-muted hover:text-text-primary'"
        >
          {{ opt }}
        </button>
      </div>
      <div class="flex items-center gap-1">
        <button
          v-for="opt in (['all', 'mobile', 'desktop'] as const)"
          :key="opt"
          @click="strategyFilter = opt"
          class="px-3 py-1.5 rounded-full text-xs font-mono border transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand/50"
          :class="strategyFilter === opt
            ? 'bg-surface-elevated border-brand text-brand'
            : 'border-border-structural text-text-muted hover:text-text-primary'"
        >
          {{ opt }}
        </button>
      </div>
    </div>

    <!-- Loading -->
    <div v-if="auditStore.loading && !auditStore.audits.length" class="flex flex-col gap-4 animate-pulse">
      <div class="h-16 bg-surface-primary rounded-panel"></div>
      <div class="h-16 bg-surface-primary rounded-panel"></div>
      <div class="h-16 bg-surface-primary rounded-panel"></div>
    </div>

    <div v-else-if="!auditStore.audits.length" class="flex flex-col items-center justify-center py-20 border border-border-structural border-dashed rounded-panel bg-surface-primary">
      <PhPulse class="w-8 h-8 text-text-muted mb-4" />
      <div class="text-lg font-medium text-text-primary mb-2 tracking-tight">NO ACTIVITY YET</div>
      <p class="text-text-secondary text-sm max-w-sm text-center">Audit runs from every monitor will appear here.</p>
    </div>

    <div v-else-if="!filtered.length" class="text-center py-16 text-text-muted text-sm">
      No runs match your filters.
    </div>

    <div v-else class="flex flex-col">
      <div
        v-for="audit in filtered"
        :key="audit.id"
        class="group flex gap-4 py-4 border-b border-border-subtle last:border-0 cursor-pointer hover:bg-surface-primary/40 transition-colors px-2 rounded-control"
        @click="router.push(`/audits/${audit.id}`)"
      >
        <!-- Strategy marker -->
        <div class="flex flex-col items-center pt-1">
          <span class="text-tech font-mono uppercase tracking-wide text-text-muted">{{ strategyLabel(audit.strategy) }}</span>
        </div>

        <div class="flex-1 min-w-0">
          <div class="flex items-center gap-3 flex-wrap">
            <span class="text-text-primary font-medium truncate">
              {{ audit.url?.label || 'Unknown monitor' }}
            </span>
            <BaseBadge :status="statusBadge(audit.status)" />
            <span
              v-if="audit.status === 'done'"
              class="font-mono text-tech"
              :class="audit.performance_score !== null && audit.performance_score >= 90 ? 'text-status-good' : audit.performance_score !== null && audit.performance_score >= 50 ? 'text-status-warning' : 'text-status-error'"
            >
              {{ formatScore(audit.performance_score) }}
            </span>
          </div>
          <div class="flex items-center gap-2 mt-1 text-xs text-text-muted font-mono">
            <span>{{ formatTimestamp(audit.triggered_at) }}</span>
            <span v-if="audit.url" class="truncate">· {{ audit.url.url }}</span>
          </div>
          <div v-if="audit.status === 'failed' && audit.error_message" class="mt-1 text-xs text-status-error">
            {{ audit.error_message }}
          </div>
        </div>

        <PhArrowRight class="w-4 h-4 text-text-muted self-center opacity-0 group-hover:opacity-100 transition-opacity" />
      </div>
    </div>
  </div>
</template>
