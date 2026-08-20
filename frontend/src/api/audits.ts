import { apiClient } from './client';
import type { AuditRun } from '../types';

export const auditApi = {
  async getAudits(urlId: string): Promise<AuditRun[]> {
    const { data } = await apiClient.get<AuditRun[]>(`/urls/${urlId}/audits`);
    return data;
  },

  async getGlobalAudits(limit?: number, offset?: number): Promise<AuditRun[]> {
    const params = new URLSearchParams();
    if (limit) params.append('limit', limit.toString());
    if (offset) params.append('offset', offset.toString());
    const { data } = await apiClient.get<AuditRun[]>(`/audits?${params.toString()}`);
    return data;
  },

  // light=true skips the multi-MB raw_json payload; used by status polling.
  // The full run (with raw_json) is fetched once with light=false.
  async getAudit(id: string, light = false): Promise<AuditRun> {
    const { data } = await apiClient.get<AuditRun>(`/audits/${id}${light ? '?light=1' : ''}`);
    return data;
  },

  async triggerAudit(urlId: string): Promise<AuditRun[]> {
    const { data } = await apiClient.post<AuditRun[]>(`/urls/${urlId}/audits`);
    return data;
  }
};
