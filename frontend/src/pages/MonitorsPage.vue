<script setup lang="ts">
import { onMounted, ref, computed } from 'vue';
import { useRouter } from 'vue-router';
import { useUrlStore } from '../stores/urlStore';
import { useAuditStore } from '../stores/auditStore';
import BaseButton from '../components/ui/BaseButton.vue';
import BaseBadge from '../components/ui/BaseBadge.vue';
import BaseModal from '../components/ui/BaseModal.vue';
import BaseInput from '../components/ui/BaseInput.vue';
import { PhPlus, PhMagnifyingGlass, PhTrash, PhPlay, PhPencil, PhX, PhCheck } from '@phosphor-icons/vue';
import { formatScore, formatTimestamp } from '../utils/format';
import { scoreStatus } from '../utils/score';
import type { MonitorUrl } from '../types';

const router = useRouter();
const urlStore = useUrlStore();
const auditStore = useAuditStore();

onMounted(() => {
  urlStore.fetchUrls();
});

const search = ref('');
const statusFilter = ref<'all' | 'active' | 'inactive'>('all');
const selected = ref<Set<string>>(new Set());
const runningIds = ref<Set<string>>(new Set());

const filtered = computed<MonitorUrl[]>(() => {
  return urlStore.urls.filter((u) => {
    const matchesSearch = u.label.toLowerCase().includes(search.value.toLowerCase()) ||
      u.url.toLowerCase().includes(search.value.toLowerCase());
    const matchesStatus =
      statusFilter.value === 'all' ||
      (statusFilter.value === 'active' && u.is_active) ||
      (statusFilter.value === 'inactive' && !u.is_active);
    return matchesSearch && matchesStatus;
  });
});

const allSelected = computed(() =>
  filtered.value.length > 0 && filtered.value.every((u) => selected.value.has(u.id))
);

function toggleSelectAll() {
  if (allSelected.value) {
    filtered.value.forEach((u) => selected.value.delete(u.id));
  } else {
    filtered.value.forEach((u) => selected.value.add(u.id));
  }
  selected.value = new Set(selected.value);
}

function toggleSelect(id: string) {
  if (selected.value.has(id)) selected.value.delete(id);
  else selected.value.add(id);
  selected.value = new Set(selected.value);
}

function lastScore(u: MonitorUrl): number | null {
  const run = u.audit_runs?.[0];
  return run?.performance_score ?? null;
}

async function toggleActive(u: MonitorUrl) {
  try {
    await urlStore.updateUrl(u.id, {
      label: u.label,
      url: u.url,
      check_interval_minutes: u.check_interval_minutes,
      is_active: !u.is_active,
    });
  } catch (e) {
    console.error(e);
  }
}

// Edit modal
const editTarget = ref<MonitorUrl | null>(null);
const editLabel = ref('');
const editUrl = ref('');
const editInterval = ref(1440);
const isSavingEdit = ref(false);
const editError = ref('');

function openEdit(u: MonitorUrl) {
  editTarget.value = u;
  editLabel.value = u.label;
  editUrl.value = u.url;
  editInterval.value = u.check_interval_minutes;
  editError.value = '';
}

async function saveEdit() {
  if (!editTarget.value) return;
  isSavingEdit.value = true;
  editError.value = '';
  try {
    await urlStore.updateUrl(editTarget.value.id, {
      label: editLabel.value,
      url: editUrl.value,
      check_interval_minutes: editInterval.value,
      is_active: editTarget.value.is_active,
    });
    editTarget.value = null;
  } catch (e: any) {
    editError.value = e?.response?.data?.error || 'Failed to save';
  } finally {
    isSavingEdit.value = false;
  }
}

// Delete modal
const deleteTarget = ref<MonitorUrl | null>(null);
const isDeleting = ref(false);

async function confirmDelete() {
  if (!deleteTarget.value) return;
  isDeleting.value = true;
  try {
    await urlStore.deleteUrl(deleteTarget.value.id);
    deleteTarget.value = null;
  } catch (e) {
    console.error(e);
    isDeleting.value = false;
  }
}

async function bulkCheckNow() {
  const ids = [...selected.value];
  for (const id of ids) {
    runningIds.value.add(id);
    runningIds.value = new Set(runningIds.value);
    try {
      const audits = await auditStore.triggerAudit(id);
      audits.forEach((a) => auditStore.startPolling(a.id));
    } catch (e) {
      console.error(e);
    }
  }
}

async function bulkDelete() {
  const ids = [...selected.value];
  for (const id of ids) {
    try {
      await urlStore.deleteUrl(id);
    } catch (e) {
      console.error(e);
    }
  }
  selected.value = new Set();
}

function clearSelection() {
  selected.value = new Set();
}
</script>

<template>
  <div class="flex flex-col min-h-[calc(100vh-64px)]">
    <!-- Page Header -->
    <header class="flex flex-col sm:flex-row justify-between items-start sm:items-end gap-6 border-b border-border-structural pb-8">
      <div>
        <h1 class="text-3xl font-medium text-text-primary tracking-tight mb-2">Monitors</h1>
        <p class="text-sm text-text-secondary">Manage every website Baseline tracks. Toggle scanning, edit, or remove monitors.</p>
      </div>
      <BaseButton variant="primary" @click="router.push('/urls/new')">
        <PhPlus weight="bold" class="w-4 h-4" />
        Add Monitor
      </BaseButton>
    </header>

    <!-- Controls -->
    <div class="flex flex-col sm:flex-row gap-4 items-start sm:items-center justify-between mb-4">
      <div class="relative w-full sm:w-80">
        <PhMagnifyingGlass class="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-text-muted" />
        <input
          v-model="search"
          type="text"
          placeholder="Search monitors…"
          class="w-full bg-surface-primary border border-border-structural rounded-control pl-9 pr-4 py-2.5 text-sm text-text-primary placeholder-text-muted focus:outline-none focus:border-brand focus:ring-1 focus:ring-brand transition-colors"
        />
      </div>
      <div class="flex items-center gap-1">
        <button
          v-for="opt in (['all', 'active', 'inactive'] as const)"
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
    </div>

    <!-- Table Area -->
    <div class="flex-1 overflow-auto pr-4" :class="{ 'pb-20': selected.size > 0 }">
      <!-- Loading -->
      <div v-if="urlStore.loading && !urlStore.urls.length" class="flex flex-col gap-4 animate-pulse">
        <div class="h-12 bg-surface-primary rounded-panel"></div>
        <div class="h-64 bg-surface-primary rounded-panel"></div>
      </div>

      <!-- Empty State -->
      <div v-else-if="!urlStore.urls.length" class="flex flex-col items-center justify-center py-20 border border-border-structural border-dashed rounded-panel bg-surface-primary">
        <PhMagnifyingGlass class="w-8 h-8 text-text-muted mb-4" />
        <div class="text-lg font-medium text-text-primary mb-2 tracking-tight">NO MONITORS YET</div>
        <p class="text-text-secondary text-sm max-w-sm text-center mb-6">Add your first website to establish a performance baseline.</p>
        <BaseButton variant="primary" @click="router.push('/urls/new')">Add Monitor</BaseButton>
      </div>

      <div v-else-if="!filtered.length" class="text-center py-16 text-text-muted text-sm">
        No monitors match your filters.
      </div>

      <!-- Table -->
      <div v-else class="overflow-x-auto border border-border-structural rounded-panel bg-canvas">
        <table class="w-full text-left text-sm whitespace-nowrap">
          <thead>
            <tr class="border-b border-border-structural bg-surface-primary text-xs font-mono text-text-muted uppercase sticky top-0 z-10">
              <th class="px-4 py-3 w-10">
                <input type="checkbox" :checked="allSelected" @change="toggleSelectAll" class="accent-brand" aria-label="Select all" />
              </th>
              <th class="px-4 py-3 font-medium">Monitor</th>
              <th class="px-4 py-3 font-medium">Interval</th>
              <th class="px-4 py-3 font-medium">Perf</th>
              <th class="px-4 py-3 font-medium">Status</th>
              <th class="px-4 py-3 font-medium">Scanning</th>
              <th class="px-4 py-3 font-medium text-right">Actions</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border-subtle">
            <tr
              v-for="u in filtered"
              :key="u.id"
              class="hover:bg-surface-primary/50 transition-colors"
              :class="{ 'bg-surface-primary/30': selected.has(u.id) }"
            >
              <td class="px-4 py-4">
                <input type="checkbox" :checked="selected.has(u.id)" @change="toggleSelect(u.id)" class="accent-brand" :aria-label="`Select ${u.label}`" />
              </td>
              <td class="px-4 py-4">
                <button class="text-left w-full" @click="router.push(`/urls/${u.id}`)">
                  <div class="text-text-primary font-medium truncate">{{ u.label }}</div>
                  <div class="text-xs text-text-muted mt-0.5 font-mono truncate">{{ u.url }}</div>
                </button>
              </td>
              <td class="px-4 py-4 font-mono text-text-secondary">{{ u.check_interval_minutes }}m</td>
              <td class="px-4 py-4">
                <span class="font-mono" :class="scoreStatus(lastScore(u)) === 'GOOD' ? 'text-status-good' : scoreStatus(lastScore(u)) === 'POOR' ? 'text-status-error' : 'text-status-warning'">
                  {{ formatScore(lastScore(u)) }}
                </span>
              </td>
              <td class="px-4 py-4">
                <BaseBadge v-if="lastScore(u) !== null" :status="scoreStatus(lastScore(u))" />
                <span v-else class="text-text-muted text-xs font-mono">NO DATA</span>
              </td>
              <td class="px-4 py-4">
                <button
                  @click="toggleActive(u)"
                  role="switch"
                  :aria-checked="u.is_active"
                  :aria-label="`Toggle scanning for ${u.label}`"
                  class="relative inline-flex h-5 w-9 items-center rounded-full transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand/50"
                  :class="u.is_active ? 'bg-brand' : 'bg-surface-elevated'"
                >
                  <span
                    class="inline-block h-3.5 w-3.5 transform rounded-full bg-canvas transition-transform duration-200"
                    :class="u.is_active ? 'translate-x-4' : 'translate-x-1'"
                  ></span>
                </button>
              </td>
              <td class="px-4 py-4 text-right">
                <div class="flex items-center justify-end gap-1.5">
                  <button
                    @click="openEdit(u)"
                    class="p-1.5 rounded-control text-text-muted hover:text-text-primary hover:bg-surface-elevated transition-colors"
                    :aria-label="`Edit ${u.label}`"
                  >
                    <PhPencil class="w-4 h-4" />
                  </button>
                  <button
                    @click="deleteTarget = u"
                    class="p-1.5 rounded-control text-text-muted hover:text-status-error hover:bg-status-error/10 transition-colors"
                    :aria-label="`Delete ${u.label}`"
                  >
                    <PhTrash class="w-4 h-4" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Fixed Bottom Bulk Action Bar - slides up from bottom, no layout shift -->
    <div
      v-if="selected.size > 0"
      class="fixed bottom-0 left-0 right-0 z-50 pointer-events-none"
      style="padding-bottom: env(safe-area-inset-bottom);"
    >
      <div class="pointer-events-auto max-w-[1400px] mx-auto px-4 sm:px-6 lg:px-8 pb-4">
        <div
          class="flex items-center justify-between gap-3 border border-brand/30 bg-brand/5 rounded-panel px-4 py-3 shadow-lg
                 transition-all duration-200 ease-out
                 transform"
        >
          <div class="flex items-center gap-3">
            <PhCheck class="w-4 h-4 text-brand flex-shrink-0" aria-hidden="true" />
            <span class="text-sm font-mono text-brand">{{ selected.size }} selected</span>
          </div>
          <div class="flex items-center gap-2 flex-shrink-0">
            <BaseButton variant="secondary" size="sm" @click="bulkCheckNow" :disabled="runningIds.size > 0">
              <PhPlay class="w-3.5 h-3.5" />
              <span v-if="runningIds.size === 0">Check Now</span>
              <span v-else class="flex items-center gap-1.5">
                <span class="w-3.5 h-3.5 border-2 border-current border-t-transparent rounded-full animate-spin" />
                Running…
              </span>
            </BaseButton>
            <BaseButton variant="danger" size="sm" @click="bulkDelete">
              <PhTrash class="w-3.5 h-3.5" /> Delete
            </BaseButton>
            <button @click="clearSelection" class="p-1.5 rounded-control text-text-muted hover:text-text-primary hover:bg-surface-elevated transition-colors" aria-label="Clear selection">
              <PhX class="w-4 h-4" />
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Edit Modal -->
    <BaseModal :show="!!editTarget" @close="editTarget = null">
      <template #header>
        <h3 class="text-lg font-medium text-text-primary tracking-tight">Edit Monitor</h3>
      </template>

      <div class="flex flex-col gap-6">
        <BaseInput id="edit-label" v-model="editLabel" label="Name" type="text" />
        <BaseInput id="edit-url" v-model="editUrl" label="URL" type="url" />
        <div class="flex flex-col gap-2">
          <label for="edit-interval" class="text-tech font-mono font-medium text-text-primary uppercase tracking-wide">Monitoring Interval</label>
          <select
            id="edit-interval"
            v-model.number="editInterval"
            class="w-full bg-surface-primary border border-border-structural rounded-control px-4 py-3 text-body text-text-primary focus:outline-none focus:border-brand focus:ring-1 focus:ring-brand transition-colors appearance-none"
          >
            <option :value="60">Every hour</option>
            <option :value="1440">Every day</option>
            <option :value="10080">Every week</option>
          </select>
        </div>
        <span v-if="editError" class="text-xs text-status-error" role="alert">{{ editError }}</span>
      </div>

      <template #footer>
        <BaseButton variant="secondary" @click="editTarget = null" :disabled="isSavingEdit">Cancel</BaseButton>
        <BaseButton variant="primary" @click="saveEdit" :disabled="isSavingEdit">
          {{ isSavingEdit ? 'Saving…' : 'Save Changes' }}
        </BaseButton>
      </template>
    </BaseModal>

    <!-- Delete Modal -->
    <BaseModal :show="!!deleteTarget" @close="deleteTarget = null">
      <template #header>
        <h3 class="text-lg font-medium text-text-primary tracking-tight">Delete Monitor</h3>
      </template>
      <div class="text-sm text-text-secondary leading-relaxed">
        <p>Are you sure you want to delete <strong class="text-text-primary">{{ deleteTarget?.label }}</strong>?</p>
        <p class="mt-2 text-text-muted">All audit history and performance data for this monitor will be permanently removed.</p>
      </div>
      <template #footer>
        <BaseButton variant="secondary" @click="deleteTarget = null" :disabled="isDeleting">Cancel</BaseButton>
        <BaseButton variant="danger" @click="confirmDelete" :disabled="isDeleting">
          {{ isDeleting ? 'Deleting…' : 'Delete Monitor' }}
        </BaseButton>
      </template>
    </BaseModal>
  </div>
</template>