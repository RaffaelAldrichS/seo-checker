import type { AuditRun } from '../types';

export type RangeFilter = '7d' | '30d' | 'all';

export const RANGE_OPTIONS: { value: RangeFilter; label: string }[] = [
  { value: '7d', label: '7 Days' },
  { value: '30d', label: '30 Days' },
  { value: 'all', label: 'All' },
];

const DAY_MS = 24 * 60 * 60 * 1000;

export function filterAuditsByRange(audits: AuditRun[], range: RangeFilter, now: Date = new Date()): AuditRun[] {
  if (range === 'all') return [...audits];
  const cutoff = now.getTime() - (range === '7d' ? 7 : 30) * DAY_MS;
  return audits.filter((audit) => new Date(audit.triggered_at).getTime() >= cutoff);
}

export function sortAuditsAscending(audits: AuditRun[]): AuditRun[] {
  return [...audits].sort((a, b) => new Date(a.triggered_at).getTime() - new Date(b.triggered_at).getTime());
}
