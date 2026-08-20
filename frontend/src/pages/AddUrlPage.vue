<script setup lang="ts">
import { ref } from 'vue';
import { useRouter } from 'vue-router';
import { useUrlStore } from '../stores/urlStore';
import BaseButton from '../components/ui/BaseButton.vue';
import BaseInput from '../components/ui/BaseInput.vue';
import { PhArrowLeft } from '@phosphor-icons/vue';

const router = useRouter();
const urlStore = useUrlStore();

const form = ref({
  label: '',
  url: '',
  check_interval_minutes: 1440
});

const isSubmitting = ref(false);
const error = ref('');

const isValidUrl = (url: string): boolean => {
  try {
    const parsed = new URL(url);
    return parsed.protocol === 'http:' || parsed.protocol === 'https:';
  } catch {
    return false;
  }
};

const fieldError = (field: 'url' | 'label'): string | undefined => {
  if (!error.value) return undefined;
  if (field === 'url' && error.value.includes('URL')) return error.value;
  if (field === 'label' && error.value.includes('Label')) return error.value;
  return undefined;
};

const submit = async () => {
  error.value = '';
  
  if (!form.value.label || !form.value.url) {
    error.value = 'Label and URL are required';
    return;
  }
  
  if (!isValidUrl(form.value.url)) {
    error.value = 'URL must start with http:// or https://';
    return;
  }
  
  try {
    isSubmitting.value = true;
    const url = await urlStore.createUrl(form.value);
    router.push(`/urls/${url.id}`);
  } catch (err: any) {
    error.value = urlStore.error || 'An error occurred';
  } finally {
    isSubmitting.value = false;
  }
};
</script>

<template>
  <div class="max-w-xl mx-auto py-10">
    <button @click="router.back()" class="flex items-center gap-2 text-text-muted hover:text-text-primary text-sm font-medium mb-8 transition-colors">
      <PhArrowLeft class="w-4 h-4" />
      Back
    </button>
    
    <div class="mb-10">
      <h1 class="text-sm font-mono font-medium text-text-secondary uppercase tracking-wider mb-2">New Monitor</h1>
      <h2 class="text-3xl font-medium text-text-primary tracking-tight">What should we watch?</h2>
    </div>

    <form @submit.prevent="submit" class="flex flex-col gap-8">
      <BaseInput
        id="url"
        v-model="form.url"
        label="URL"
        type="url"
        placeholder="https://example.com"
        required
        :error="fieldError('url') ?? null"
      />

      <BaseInput
        id="label"
        v-model="form.label"
        label="Name"
        type="text"
        placeholder="Client Website"
        required
        :error="fieldError('label') ?? null"
      />

      <div class="flex flex-col gap-2">
        <label for="interval" class="text-tech font-mono font-medium text-text-primary uppercase tracking-wide">Monitoring Interval</label>
        <select 
          id="interval"
          v-model.number="form.check_interval_minutes"
          class="w-full bg-surface-primary border border-border-structural rounded-control px-4 py-3 text-body text-text-primary focus:outline-none focus:border-brand focus:ring-1 focus:ring-brand transition-colors appearance-none"
        >
          <option :value="60">Every hour</option>
          <option :value="1440">Every day</option>
          <option :value="10080">Every week</option>
        </select>
        <span class="text-xs text-text-muted">How often Baseline should re-check this website.</span>
      </div>

      <div v-if="error" class="text-status-error text-sm" role="alert">
        {{ error }}
      </div>
      
      <div class="pt-4 flex flex-col gap-4">
        <div class="text-xs text-text-muted">Your first audit runs immediately after you save this monitor.</div>
        <BaseButton variant="primary" type="submit" class="w-full sm:w-auto self-start" :disabled="isSubmitting">
          {{ isSubmitting ? 'Adding...' : 'ADD MONITOR ↗' }}
        </BaseButton>
      </div>
    </form>
  </div>
</template>
