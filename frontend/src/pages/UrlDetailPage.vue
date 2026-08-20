<script setup lang="ts">
import { onMounted, onUnmounted, computed, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useUrlStore } from '../stores/urlStore';
import { useAuditStore } from '../stores/auditStore';
import ScoreDisplay from '../components/score/ScoreDisplay.vue';
import AuditProgress from '../components/audit/AuditProgress.vue';
import BaseButton from '../components/ui/BaseButton.vue';
import BaseBadge from '../components/ui/BaseBadge.vue';
import BaseModal from '../components/ui/BaseModal.vue';
import { PhArrowLeft, PhClock, PhTrash, PhWarning } from '@phosphor-icons/vue';
import StrategyToggle, { type DeviceStrategy } from '../components/ui/StrategyToggle.vue';
import { formatDuration, formatCls, formatAuditDate } from '../utils/format';

const route = useRoute();
const router = useRouter();
const urlStore = useUrlStore();
const auditStore = useAuditStore();

const urlId = computed(() => route.params.id as string);
const strategy = ref<DeviceStrategy>('mobile');

onMounted(async () => {
  await urlStore.fetchUrl(urlId.value);
  await auditStore.fetchAudits(urlId.value);
});

onUnmounted(() => {
  auditStore.stopAllPolling();
});

const currentUrl = computed(() => urlStore.currentUrl);
const filteredAudits = computed(() => auditStore.audits.filter((a) => a.strategy === strategy.value || !a.strategy));
const latestAudit = computed(() => filteredAudits.value[0] || null);

const isRunning = computed(() => {
  return latestAudit.value?.status === 'pending' || latestAudit.value?.status === 'running';
});

// Watch for pending/running status to start polling
watch(latestAudit, (newAudit) => {
  if (newAudit && (newAudit.status === 'pending' || newAudit.status === 'running')) {
    auditStore.startPolling(newAudit.id, () => {
      urlStore.fetchUrl(urlId.value); // refresh url after done
    });
  }
}, { immediate: true });

const triggerError = ref('');
const isDeleteModalOpen = ref(false);
const isDeleting = ref(false);

const handleCheckNow = async () => {
  try {
    const audits = await auditStore.triggerAudit(urlId.value);
    triggerError.value = '';
    let completedCount = 0;
    audits.forEach((audit) => {
      auditStore.startPolling(audit.id, () => {
        completedCount++;
        if (completedCount === audits.length) {
          urlStore.fetchUrl(urlId.value);
        }
      });
    });
  } catch (err: any) {
    // Backend already returns a clear reason (409 concurrent run, 429 rate
    // limit, 503 queue full); network/timeout failures use a fallback. Never
    // fail silently — the button must not look like it did nothing.
    triggerError.value = err?.response?.data?.error || 'Failed to trigger audit';
  }
};

const handleDelete = async () => {
  try {
    isDeleting.value = true;
    await urlStore.deleteUrl(urlId.value);
    router.push('/');
  } catch (e) {
    console.error(e);
    isDeleting.value = false;
    isDeleteModalOpen.value = false;
  }
};
</script>

<template>
  <div>
    <template v-if="urlStore.loading && !currentUrl">
      <div class="flex flex-col gap-6 animate-pulse">
        <div class="h-8 w-64 bg-surface-primary rounded-control"></div>
        <div class="h-48 bg-surface-primary rounded-panel"></div>
        <div class="h-64 bg-surface-primary rounded-panel"></div>
      </div>
    </template>
    <template v-else-if="currentUrl">
      <div class="flex flex-col gap-10">
    <!-- Header -->
    <header>
      <button @click="router.push('/')" class="flex items-center gap-2 text-text-muted hover:text-text-primary text-sm font-medium mb-8 transition-colors">
        <PhArrowLeft class="w-4 h-4" />
        Back to Overview
      </button>

      <div class="flex flex-col sm:flex-row justify-between items-start sm:items-end gap-6 border-b border-border-structural pb-8">
        <div>
          <h1 class="text-3xl font-medium text-text-primary tracking-tight mb-2">{{ currentUrl.label }}</h1>
          <div class="flex flex-wrap items-center gap-x-4 gap-y-2 text-sm">
            <a :href="currentUrl.url" target="_blank" class="text-text-secondary hover:text-text-primary underline decoration-border-structural underline-offset-4">{{ currentUrl.url }}</a>
            <span class="text-border-structural">•</span>
            <span class="text-text-muted flex items-center gap-1.5 font-mono text-meta uppercase">
              <PhClock class="w-3.5 h-3.5" />
              Interval: {{ currentUrl.check_interval_minutes }}m
            </span>
          </div>
        </div>

        <div class="flex items-center gap-3">
          <StrategyToggle v-model="strategy" />
          <BaseButton variant="secondary" @click="handleCheckNow" :disabled="isRunning">
            Check Now
          </BaseButton>
          <BaseButton variant="secondary" @click="router.push(`/urls/${urlId}/history`)">
            History
          </BaseButton>
          <BaseButton variant="danger" size="sm" @click="isDeleteModalOpen = true">
            <PhTrash class="w-4 h-4" />
          </BaseButton>
        </div>
      </div>
    </header>

    <div v-if="triggerError" class="mt-6 border border-status-error/30 rounded-panel bg-status-error/5 px-4 py-3 text-sm text-status-error">
      {{ triggerError }}
    </div>

    <!-- Latest Audit State -->
    <div v-if="isRunning || latestAudit?.status === 'failed'">
      <div class="border border-border-structural rounded-panel bg-surface-primary py-12 px-6">
        <AuditProgress :status="latestAudit?.status || null" @retry="handleCheckNow" />
      </div>
    </div>

    <!-- Scores -->
    <template v-else-if="latestAudit?.status === 'done'">
      <section>
        <div class="flex items-center justify-between mb-6">
          <h2 class="text-xs font-mono font-medium text-text-secondary uppercase tracking-wider">Latest Audit Scores</h2>
          <div class="flex items-center gap-3">
            <span class="text-xs font-mono text-status-good uppercase tracking-wide">Audit Complete</span>
            <span class="text-xs font-mono text-text-muted">
              {{ formatAuditDate(latestAudit.created_at) }}
            </span>
          </div>
        </div>
        
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6">
          <div class="border border-border-structural rounded-panel bg-surface-primary p-6">
            <ScoreDisplay :score="latestAudit.performance_score" label="Performance" />
          </div>
          <div class="border border-border-structural rounded-panel bg-surface-primary p-6">
            <ScoreDisplay :score="latestAudit.accessibility_score" label="Accessibility" />
          </div>
          <div class="border border-border-structural rounded-panel bg-surface-primary p-6">
            <ScoreDisplay :score="latestAudit.best_practices_score" label="Best Practices" />
          </div>
          <div class="border border-border-structural rounded-panel bg-surface-primary p-6">
            <ScoreDisplay :score="latestAudit.seo_score" label="SEO" />
          </div>
        </div>
      </section>

      <!-- Core Web Vitals -->
      <section>
        <h2 class="text-xs font-mono font-medium text-text-secondary uppercase tracking-wider mb-6">Core Web Vitals</h2>
        
        <div class="grid grid-cols-2 lg:grid-cols-3 gap-x-12 gap-y-8 p-8 border border-border-structural rounded-panel bg-surface-primary">
          <!-- LCP -->
          <div class="flex flex-col gap-1 border-l-2 border-border-structural pl-4">
            <span class="text-xs font-mono text-text-muted">LCP</span>
            <span class="text-xl font-mono text-text-primary">{{ formatDuration(latestAudit.lcp) }}</span>
          </div>
          <!-- CLS -->
          <div class="flex flex-col gap-1 border-l-2 border-border-structural pl-4">
            <span class="text-xs font-mono text-text-muted">CLS</span>
            <span class="text-xl font-mono text-text-primary">{{ formatCls(latestAudit.cls) }}</span>
          </div>
          <!-- TBT -->
          <div class="flex flex-col gap-1 border-l-2 border-border-structural pl-4">
            <span class="text-xs font-mono text-text-muted">TBT</span>
            <span class="text-xl font-mono text-text-primary">{{ formatDuration(latestAudit.tbt) }}</span>
          </div>
          <!-- INP -->
          <div class="flex flex-col gap-1 border-l-2 border-border-structural pl-4">
            <span class="text-xs font-mono text-text-muted">INP</span>
            <span class="text-xl font-mono text-text-primary">{{ formatDuration(latestAudit.inp) }}</span>
          </div>
          <!-- TTFB -->
          <div class="flex flex-col gap-1 border-l-2 border-border-structural pl-4">
            <span class="text-xs font-mono text-text-muted">TTFB</span>
            <span class="text-xl font-mono text-text-primary">{{ formatDuration(latestAudit.ttfb) }}</span>
          </div>
          <!-- FCP -->
          <div class="flex flex-col gap-1 border-l-2 border-border-structural pl-4">
            <span class="text-xs font-mono text-text-muted">FCP</span>
            <span class="text-xl font-mono text-text-primary">{{ formatDuration(latestAudit.fcp) }}</span>
          </div>
        </div>
      </section>
    </template>
    <div v-else class="text-center py-20 border border-border-structural border-dashed rounded-panel bg-surface-primary">
       <div class="text-text-primary font-medium mb-2">No {{ strategy === 'desktop' ? 'Desktop' : 'Mobile' }} audits yet</div>
       <div class="text-sm text-text-secondary">Click Check Now to start an audit.</div>
    </div>

    <!-- Delete Confirmation Modal -->
    <BaseModal :show="isDeleteModalOpen" @close="isDeleteModalOpen = false">
      <template #header>
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-full bg-status-error/10 flex items-center justify-center">
            <PhWarning class="w-5 h-5 text-status-error" weight="bold" />
          </div>
          <h3 class="text-lg font-medium text-text-primary tracking-tight">Delete Monitor</h3>
        </div>
      </template>

      <div class="text-sm text-text-secondary leading-relaxed">
        <p>Are you sure you want to delete <strong class="text-text-primary">{{ currentUrl?.label }}</strong>?</p>
        <p class="mt-2 text-text-muted">All audit history and performance data for this monitor will be permanently removed. This action cannot be undone.</p>
      </div>

      <template #footer>
        <BaseButton variant="secondary" @click="isDeleteModalOpen = false" :disabled="isDeleting">
          Cancel
        </BaseButton>
        <BaseButton variant="danger" @click="handleDelete" :disabled="isDeleting">
          {{ isDeleting ? 'Deleting...' : 'Delete Monitor' }}
        </BaseButton>
      </template>
    </BaseModal>
    </div>
    </template>
  </div>
</template>
