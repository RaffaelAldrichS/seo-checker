import { apiClient } from './client';
import type { AuditRun } from '../types';

export const auditApi = {
  async getAudits(urlId: string): Promise<AuditRun[]> {
    const { data } = await apiClient.get<AuditRun[]>(`/urls/${urlId}/audits`);
    return data;
  },

  async getAudit(id: string): Promise<AuditRun> {
    const { data } = await apiClient.get<AuditRun>(`/audits/${id}`);
    return data;
  },

  async triggerAudit(urlId: string): Promise<AuditRun> {
    const { data } = await apiClient.post<AuditRun>(`/urls/${urlId}/audits`);
    return data;
  }
};
