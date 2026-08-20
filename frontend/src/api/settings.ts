import { apiClient } from './client';

export interface Settings {
  psi_api_key: string;
  default_check_interval: number;
  retention_days: number;
}

export const settingsApi = {
  getSettings: async (): Promise<Settings> => {
    const response = await apiClient.get<Settings>('/settings');
    return response.data;
  },

  updateSettings: async (settings: Settings): Promise<{ message: string }> => {
    const response = await apiClient.put<{ message: string }>('/settings', settings);
    return response.data;
  },
};
