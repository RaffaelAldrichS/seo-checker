<script setup lang="ts">
import { ref } from 'vue';
import { useRouter } from 'vue-router';
import { useUrlStore } from '../stores/urlStore';
import BaseButton from '../components/ui/BaseButton.vue';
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
      <div class="flex flex-col gap-2">
        <label for="url" class="text-sm font-medium text-text-primary uppercase tracking-wide text-[11px] font-mono">URL</label>
        <input 
          id="url"
          v-model="form.url"
          type="url" 
          placeholder="https://example.com"
          class="w-full bg-surface-primary border border-border-structural rounded-lg px-4 py-3 text-base text-text-primary placeholder-text-muted focus:outline-none focus:border-brand focus:ring-1 focus:ring-brand transition-colors"
          required
        />
      </div>
      
      <div class="flex flex-col gap-2">
        <label for="label" class="text-sm font-medium text-text-primary uppercase tracking-wide text-[11px] font-mono">Name</label>
        <input 
          id="label"
          v-model="form.label"
          type="text" 
          placeholder="Client Website"
          class="w-full bg-surface-primary border border-border-structural rounded-lg px-4 py-3 text-base text-text-primary placeholder-text-muted focus:outline-none focus:border-brand focus:ring-1 focus:ring-brand transition-colors"
          required
        />
      </div>

      <div class="flex flex-col gap-2">
        <label for="interval" class="text-sm font-medium text-text-primary uppercase tracking-wide text-[11px] font-mono">Monitoring Interval</label>
        <select 
          id="interval"
          v-model.number="form.check_interval_minutes"
          class="w-full bg-surface-primary border border-border-structural rounded-lg px-4 py-3 text-base text-text-primary focus:outline-none focus:border-brand focus:ring-1 focus:ring-brand transition-colors appearance-none"
        >
          <option :value="60">Every hour</option>
          <option :value="1440">Every day</option>
          <option :value="10080">Every week</option>
        </select>
      </div>

      <div v-if="error" class="text-status-error text-sm">
        {{ error }}
      </div>
      
      <div class="pt-4 flex flex-col gap-4">
        <div class="text-xs text-text-muted">Your first audit will run when you click Check Now on the monitor page.</div>
        <BaseButton variant="primary" type="submit" class="w-full sm:w-auto self-start" :disabled="isSubmitting">
          {{ isSubmitting ? 'Adding...' : 'ADD MONITOR ↗' }}
        </BaseButton>
      </div>
    </form>
  </div>
</template>
