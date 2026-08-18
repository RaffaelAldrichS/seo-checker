import { apiClient } from './client';
import type { MonitorUrl, CreateUrlPayload } from '../types';

export const urlApi = {
  async getUrls(): Promise<MonitorUrl[]> {
    const { data } = await apiClient.get<{ urls: MonitorUrl[] }>('/urls');
    return data.urls;
  },

  async getUrl(id: string): Promise<MonitorUrl> {
    const { data } = await apiClient.get<{ url: MonitorUrl }>(`/urls/${id}`);
    return data.url;
  },

  async createUrl(payload: CreateUrlPayload): Promise<MonitorUrl> {
    const { data } = await apiClient.post<{ url: MonitorUrl }>('/urls', payload);
    return data.url;
  },

  async updateUrl(id: string, payload: Partial<CreateUrlPayload>): Promise<MonitorUrl> {
    const { data } = await apiClient.put<{ url: MonitorUrl }>(`/urls/${id}`, payload);
    return data.url;
  },

  async deleteUrl(id: string): Promise<void> {
    await apiClient.delete(`/urls/${id}`);
  }
};
