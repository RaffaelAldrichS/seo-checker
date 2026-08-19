<script setup lang="ts">
import { onMounted, onUnmounted, computed, ref } from 'vue';
import { useRouter } from 'vue-router';
import { useUrlStore } from '../stores/urlStore';
import { useAuditStore } from '../stores/auditStore';
import BaseButton from '../components/ui/BaseButton.vue';
import BaseBadge from '../components/ui/BaseBadge.vue';
import { PhClock, PhPlus, PhChartLine } from '@phosphor-icons/vue';
import { formatDistanceToNow } from 'date-fns';

const router = useRouter();
const urlStore = useUrlStore();
const auditStore = useAuditStore();

const triggerError = ref('');

onMounted(() => {
  urlStore.fetchUrls();
});

onUnmounted(() => {
  auditStore.stopAllPolling();
});

const handleCheckNow = async (urlId: string) => {
  try {
    const audit = await auditStore.triggerAudit(urlId);
    triggerError.value = '';
    auditStore.startPolling(audit.id, () => {
      urlStore.fetchUrls(); // Refresh list to get updated last_audit_at
    });
  } catch (err: any) {
    // Backend already returns a clear reason (409 concurrent run, 429 rate
    // limit, 503 queue full); network/timeout failures use a fallback. Never
    // fail silently — the button must not look like it did nothing.
    triggerError.value = err?.response?.data?.error || 'Failed to trigger audit';
  }
};

const getHealthStatus = (score: number | null) => {
  if (score === null) return 'PENDING';
  if (score >= 90) return 'GOOD';
  if (score >= 70) return 'WATCH';
  if (score >= 50) return 'NEEDS IMPROVEMENT';
  return 'POOR';
};

const aggregateScore = computed(() => {
  if (!urlStore.urls.length) return null;
  // A score of 0 is a legitimate Lighthouse result (total failure), not
  // "missing" data — keep it in the average. Only null scores are excluded.
  const urlsWithScore = urlStore.urls.filter((u) => u.audit_runs?.[0]?.performance_score !== null && u.audit_runs?.[0]?.performance_score !== undefined);
  if (!urlsWithScore.length) return null;
  const sum = urlsWithScore.reduce((acc, u) => acc + (u.audit_runs?.[0]?.performance_score ?? 0), 0);
  return Math.round(sum / urlsWithScore.length);
});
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
      <div class="h-32 bg-surface-primary rounded-xl"></div>
      <div class="h-64 bg-surface-primary rounded-xl"></div>
    </div>

    <div v-else-if="urlStore.error" class="border border-status-error/30 rounded-xl bg-status-error/5 p-6">
      <div class="text-status-error font-medium mb-1">Failed to load monitors</div>
      <div class="text-sm text-text-secondary mb-4">{{ urlStore.error }}</div>
      <BaseButton variant="secondary" @click="urlStore.fetchUrls()">Retry</BaseButton>
    </div>

    <div v-else-if="!urlStore.urls.length" class="flex flex-col items-center justify-center py-20 border border-border-structural border-dashed rounded-xl bg-surface-primary">
      <div class="text-lg font-medium text-text-primary mb-2 tracking-tight">NO MONITORS YET</div>
      <p class="text-text-secondary text-sm mb-6 max-w-sm text-center">Add your first website to establish a performance baseline.</p>
      <BaseButton variant="primary" @click="router.push('/urls/new')">
        <PhPlus weight="bold" class="w-4 h-4" />
        Add Monitor
      </BaseButton>
    </div>

    <template v-else>
      <div v-if="triggerError" class="mb-6 border border-status-error/30 rounded-xl bg-status-error/5 px-4 py-3 text-sm text-status-error">
        {{ triggerError }}
      </div>

      <section v-if="aggregateScore !== null" class="border border-border-structural rounded-xl bg-surface-primary p-6 md:p-8 relative overflow-hidden">
        <div class="absolute right-0 top-0 w-64 h-full bg-gradient-to-l from-brand/5 to-transparent pointer-events-none"></div>
        <h2 class="text-xs font-mono font-medium text-text-secondary mb-4 uppercase tracking-wider">Site Health</h2>
        <div class="flex items-end gap-6">
          <div class="text-6xl font-mono text-text-primary leading-none">{{ aggregateScore }}</div>
          <div class="flex flex-col pb-1 gap-1">
            <BaseBadge :status="getHealthStatus(aggregateScore)" />
          </div>
        </div>
      </section>

      <section>
        <div class="flex items-center justify-between mb-4">
          <h2 class="text-sm font-mono font-medium text-text-primary uppercase tracking-wider">Monitored Sites</h2>
        </div>
        
        <div class="overflow-x-auto border border-border-structural rounded-xl bg-canvas">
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
                  <BaseBadge :status="getHealthStatus(url.audit_runs?.[0]?.performance_score ?? null)" />
                </td>
                <td class="px-4 py-4">
                  <span class="font-mono text-text-primary">{{ url.audit_runs?.[0]?.performance_score ?? '—' }}</span>
                </td>
                <td class="px-4 py-4">
                  <div class="flex items-center gap-1.5 text-text-secondary text-xs">
                    <PhClock class="w-3.5 h-3.5" />
                    {{ url.last_audit_at ? formatDistanceToNow(new Date(url.last_audit_at), { addSuffix: true }) : 'Never' }}
                  </div>
                </td>
                <td class="px-4 py-4">
                  <span class="inline-flex items-center gap-1.5 text-xs text-text-secondary">
                    <span class="w-1.5 h-1.5 rounded-full" :class="url.is_active ? 'bg-brand' : 'bg-text-muted'"></span>
                    {{ url.is_active ? 'Active' : 'Inactive' }}
                  </span>
                </td>
                <td class="px-4 py-4 text-right">
                  <div class="flex items-center justify-end gap-2" @click.stop>
                    <BaseButton variant="secondary" class="!px-3 !py-1.5 !text-xs" @click="handleCheckNow(url.id)">
                      Check Now
                    </BaseButton>
                    <BaseButton variant="secondary" class="!px-3 !py-1.5 !text-xs" @click="router.push(`/urls/${url.id}/history`)">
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
