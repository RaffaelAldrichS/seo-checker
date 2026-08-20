import { defineStore } from 'pinia';
import { ref } from 'vue';
import { settingsApi, type Settings } from '../api/settings';

export const useSettingsStore = defineStore('settings', () => {
  const settings = ref<Settings | null>(null);
  const loading = ref(false);
  const error = ref<string | null>(null);

  const fetchSettings = async () => {
    loading.value = true;
    error.value = null;
    try {
      settings.value = await settingsApi.getSettings();
    } catch (err: any) {
      error.value = err.response?.data?.error || 'Failed to load settings';
      console.error(err);
    } finally {
      loading.value = false;
    }
  };

  const saveSettings = async (newSettings: Settings) => {
    loading.value = true;
    error.value = null;
    try {
      await settingsApi.updateSettings(newSettings);
      settings.value = newSettings;
    } catch (err: any) {
      error.value = err.response?.data?.error || 'Failed to save settings';
      console.error(err);
      throw err;
    } finally {
      loading.value = false;
    }
  };

  return {
    settings,
    loading,
    error,
    fetchSettings,
    saveSettings,
  };
});
