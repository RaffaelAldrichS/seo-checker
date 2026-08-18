import { apiClient } from './client';
import type { MonitorUrl, CreateUrlPayload } from '../types';

export const urlApi = {
  async getUrls(): Promise<MonitorUrl[]> {
    const { data } = await apiClient.get<MonitorUrl[]>('/urls');
    return data;
  },

  async getUrl(id: string): Promise<MonitorUrl> {
    const { data } = await apiClient.get<MonitorUrl>(`/urls/${id}`);
    return data;
  },

  async createUrl(payload: CreateUrlPayload): Promise<MonitorUrl> {
    const { data } = await apiClient.post<MonitorUrl>('/urls', payload);
    return data;
  },

  async updateUrl(id: string, payload: Partial<CreateUrlPayload>): Promise<MonitorUrl> {
    const { data } = await apiClient.put<MonitorUrl>(`/urls/${id}`, payload);
    return data;
  },

  async deleteUrl(id: string): Promise<void> {
    await apiClient.delete(`/urls/${id}`);
  }
};
