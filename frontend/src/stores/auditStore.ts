import { defineStore } from 'pinia';
import { ref } from 'vue';
import { auditApi } from '../api/audits';
import type { AuditRun } from '../types';

export const useAuditStore = defineStore('audit', () => {
  const audits = ref<AuditRun[]>([]);
  const currentAudit = ref<AuditRun | null>(null);
  const loading = ref(false);
  const error = ref<string | null>(null);

  // For polling
  const activePolls = ref<Set<string>>(new Set());
  const timers = ref<Record<string, number>>({});

  async function fetchAudits(urlId: string) {
    loading.value = true;
    error.value = null;
    try {
      audits.value = await auditApi.getAudits(urlId);
    } catch (err: any) {
      error.value = err.response?.data?.error || 'Failed to fetch audits';
    } finally {
      loading.value = false;
    }
  }

  async function fetchGlobalAudits(limit?: number, offset?: number) {
    loading.value = true;
    error.value = null;
    try {
      audits.value = await auditApi.getGlobalAudits(limit, offset);
    } catch (err: any) {
      error.value = err.response?.data?.error || 'Failed to fetch global audits';
    } finally {
      loading.value = false;
    }
  }

  async function fetchAudit(id: string) {
    loading.value = true;
    error.value = null;
    try {
      currentAudit.value = await auditApi.getAudit(id);
      return currentAudit.value;
    } catch (err: any) {
      error.value = err.response?.data?.error || 'Failed to fetch audit';
      throw err;
    } finally {
      loading.value = false;
    }
  }

  async function triggerAudit(urlId: string) {
    error.value = null;
    try {
      const newAudits = await auditApi.triggerAudit(urlId);
      // Prepend to list if we are on the detail page viewing this list
      audits.value = [...newAudits, ...audits.value];
      return newAudits;
    } catch (err: any) {
      error.value = err.response?.data?.error || 'Failed to trigger audit';
      throw err;
    }
  }

  // Gather audit history across many URLs at once (dashboard drift/delta).
  // Uses the existing /urls/:id/audits endpoint; runs are filtered to done +
  // mobile so the drift computation stays on real data only.
  async function fetchHistoryBatch(urlIds: string[]): Promise<AuditRun[]> {
    const settled = await Promise.allSettled(urlIds.map((id) => auditApi.getAudits(id)));
    const all: AuditRun[] = [];
    settled.forEach((r) => {
      if (r.status === 'fulfilled') all.push(...r.value);
    });
    return all;
  }

  function startPolling(auditId: string, onComplete?: (audit: AuditRun) => void) {
    if (activePolls.value.has(auditId)) return;
    activePolls.value.add(auditId);

    const poll = async () => {
      if (!activePolls.value.has(auditId)) return;

      try {
        // Light poll: status/scores only, never the multi-MB raw_json. The
        // full payload is fetched once in fetchAudit when the page opens.
        const audit = await auditApi.getAudit(auditId, true);
        
        // Update audits list if it contains this audit
        const index = audits.value.findIndex(a => a.id === auditId);
        if (index !== -1) {
          audits.value[index] = audit;
        }

        if (currentAudit.value?.id === auditId) {
          currentAudit.value = audit;
        }

        if (audit.status === 'done' || audit.status === 'failed') {
          stopPolling(auditId);
          if (onComplete) onComplete(audit);
        } else {
          timers.value[auditId] = window.setTimeout(poll, 3000);
        }
      } catch (err) {
        console.error('Polling error', err);
        // Retry anyway or stop depending on strictness
        timers.value[auditId] = window.setTimeout(poll, 5000);
      }
    };

    poll();
  }

  function stopPolling(auditId: string) {
    activePolls.value.delete(auditId);
    if (timers.value[auditId]) {
      clearTimeout(timers.value[auditId]);
      delete timers.value[auditId];
    }
  }

  function stopAllPolling() {
    activePolls.value.forEach(id => stopPolling(id));
  }

  return {
    audits,
    currentAudit,
    loading,
    error,
    fetchAudits,
    fetchGlobalAudits,
    fetchAudit,
    triggerAudit,
    fetchHistoryBatch,
    startPolling,
    stopPolling,
    stopAllPolling
  };
});
