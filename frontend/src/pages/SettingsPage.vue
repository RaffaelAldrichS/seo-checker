<script setup lang="ts">
import { onMounted, ref, computed } from 'vue';
import { useSettingsStore } from '../stores/settingsStore';
import BaseButton from '../components/ui/BaseButton.vue';
import BaseInput from '../components/ui/BaseInput.vue';
import { PhGear, PhEye, PhEyeSlash } from '@phosphor-icons/vue';

const settingsStore = useSettingsStore();

const apiKeyInput = ref('');
const showApiKey = ref(false);
const interval = ref(1440);
const retention = ref(30);
const isSaving = ref(false);
const saved = ref(false);

onMounted(async () => {
  await settingsStore.fetchSettings();
  if (settingsStore.settings) {
    interval.value = settingsStore.settings.default_check_interval;
    retention.value = settingsStore.settings.retention_days;
  }
});

const currentKeyMasked = computed(() => settingsStore.settings?.psi_api_key || '');

async function save() {
  isSaving.value = true;
  saved.value = false;
  try {
    await settingsStore.saveSettings({
      psi_api_key: apiKeyInput.value,
      default_check_interval: interval.value,
      retention_days: retention.value,
    });
    apiKeyInput.value = '';
    saved.value = true;
    setTimeout(() => (saved.value = false), 3000);
  } catch (e) {
    console.error(e);
  } finally {
    isSaving.value = false;
  }
}
</script>

<template>
  <div class="flex flex-col gap-10 max-w-2xl">
    <header class="border-b border-border-structural pb-8">
      <h1 class="text-3xl font-medium text-text-primary tracking-tight mb-2">Settings</h1>
      <p class="text-sm text-text-secondary">System configuration for Baseline. Changes apply on save.</p>
    </header>

    <div v-if="settingsStore.loading" class="h-64 bg-surface-primary rounded-panel animate-pulse"></div>

    <div v-else class="flex flex-col gap-8">
      <!-- API Key -->
      <section class="border border-border-structural rounded-panel bg-surface-primary p-6">
        <h2 class="text-xs font-mono font-medium text-text-secondary uppercase tracking-wider mb-1">PageSpeed Insights API Key</h2>
        <p class="text-sm text-text-muted mb-4">Used for Google PageSpeed audits. If unset, requests fall back to the server environment key. Leave blank to keep the current key.</p>

        <div v-if="currentKeyMasked" class="text-xs font-mono text-text-muted mb-3">Current key: {{ currentKeyMasked }}</div>

        <div class="relative">
          <input
            v-model="apiKeyInput"
            :type="showApiKey ? 'text' : 'password'"
            placeholder="AIza…"
            class="w-full bg-surface-primary border border-border-structural rounded-control px-4 py-3 pr-11 text-body text-text-primary placeholder-text-muted focus:outline-none focus:border-brand focus:ring-1 focus:ring-brand transition-colors font-mono"
          />
          <button
            type="button"
            @click="showApiKey = !showApiKey"
            class="absolute right-3 top-1/2 -translate-y-1/2 text-text-muted hover:text-text-primary"
            :aria-label="showApiKey ? 'Hide API key' : 'Show API key'"
          >
            <PhEye v-if="!showApiKey" class="w-4 h-4" />
            <PhEyeSlash v-else class="w-4 h-4" />
          </button>
        </div>
      </section>

      <!-- Default Interval -->
      <section class="border border-border-structural rounded-panel bg-surface-primary p-6">
        <h2 class="text-xs font-mono font-medium text-text-secondary uppercase tracking-wider mb-4">Default Monitoring Interval</h2>
        <div class="flex flex-col gap-2">
          <label for="interval" class="text-tech font-mono font-medium text-text-primary uppercase tracking-wide">New Monitors Check Every</label>
          <select
            id="interval"
            v-model.number="interval"
            class="w-full bg-surface-primary border border-border-structural rounded-control px-4 py-3 text-body text-text-primary focus:outline-none focus:border-brand focus:ring-1 focus:ring-brand transition-colors appearance-none"
          >
            <option :value="60">Every hour</option>
            <option :value="1440">Every day</option>
            <option :value="10080">Every week</option>
          </select>
          <span class="text-xs text-text-muted">Applied when a new monitor is created without an explicit interval.</span>
        </div>
      </section>

      <!-- Retention -->
      <section class="border border-border-structural rounded-panel bg-surface-primary p-6">
        <h2 class="text-xs font-mono font-medium text-text-secondary uppercase tracking-wider mb-4">Data Retention</h2>
        <BaseInput
          id="retention"
          v-model="retention"
          label="Raw Audit Retention (days)"
          type="number"
          helper="Older raw audit payloads are pruned to keep the database bounded. Set 0 to disable pruning."
        />
      </section>

      <!-- Save -->
      <div class="flex items-center gap-3">
        <BaseButton variant="primary" @click="save" :disabled="isSaving">
          {{ isSaving ? 'Saving…' : 'Save Settings' }}
        </BaseButton>
        <span v-if="saved" class="text-sm font-mono text-status-good">SAVED</span>
      </div>

      <div v-if="settingsStore.error" class="text-sm text-status-error" role="alert">{{ settingsStore.error }}</div>
    </div>
  </div>
</template>
