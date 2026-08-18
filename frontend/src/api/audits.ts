import { apiClient } from './client';
import type { AuditRun } from '../types';

export const auditApi = {
  async getAudits(urlId: string): Promise<AuditRun[]> {
    const { data } = await apiClient.get<{ audits: AuditRun[] }>(`/urls/${urlId}/audits`);
    return data.audits;
  },

  async getAudit(id: string): Promise<AuditRun> {
    const { data } = await apiClient.get<{ audit: AuditRun }>(`/audits/${id}`);
    return data.audit;
  },

  async triggerAudit(urlId: string): Promise<AuditRun> {
    const { data } = await apiClient.post<{ audit: AuditRun }>(`/urls/${urlId}/audits`);
    return data.audit;
  }
};
