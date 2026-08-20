import { defineStore } from 'pinia';
import { ref } from 'vue';
import { urlApi } from '../api/urls';
import type { MonitorUrl, CreateUrlPayload } from '../types';

export const useUrlStore = defineStore('url', () => {
  const urls = ref<MonitorUrl[]>([]);
  const currentUrl = ref<MonitorUrl | null>(null);
  const loading = ref(false);
  const error = ref<string | null>(null);

  async function fetchUrls() {
    loading.value = true;
    error.value = null;
    try {
      urls.value = await urlApi.getUrls();
    } catch (err: any) {
      error.value = err.response?.data?.error || 'Failed to fetch URLs';
    } finally {
      loading.value = false;
    }
  }

  async function fetchUrl(id: string) {
    loading.value = true;
    error.value = null;
    try {
      currentUrl.value = await urlApi.getUrl(id);
    } catch (err: any) {
      error.value = err.response?.data?.error || 'Failed to fetch URL';
    } finally {
      loading.value = false;
    }
  }

  async function createUrl(payload: CreateUrlPayload) {
    loading.value = true;
    error.value = null;
    try {
      const url = await urlApi.createUrl(payload);
      urls.value.push(url);
      return url;
    } catch (err: any) {
      error.value = err.response?.data?.error || 'Failed to create URL';
      throw err;
    } finally {
      loading.value = false;
    }
  }

  async function deleteUrl(id: string) {
    loading.value = true;
    error.value = null;
    try {
      await urlApi.deleteUrl(id);
      urls.value = urls.value.filter(u => u.id !== id);
      if (currentUrl.value?.id === id) {
        currentUrl.value = null;
      }
    } catch (err: any) {
      error.value = err.response?.data?.error || 'Failed to delete URL';
      throw err;
    } finally {
      loading.value = false;
    }
  }

  async function updateUrl(id: string, payload: Partial<CreateUrlPayload>) {
    error.value = null;
    try {
      const updated = await urlApi.updateUrl(id, payload);
      const idx = urls.value.findIndex(u => u.id === id);
      if (idx !== -1) urls.value[idx] = updated;
      if (currentUrl.value?.id === id) currentUrl.value = updated;
      return updated;
    } catch (err: any) {
      error.value = err.response?.data?.error || 'Failed to update URL';
      throw err;
    }
  }

  return {
    urls,
    currentUrl,
    loading,
    error,
    fetchUrls,
    fetchUrl,
    createUrl,
    deleteUrl,
    updateUrl
  };
});
