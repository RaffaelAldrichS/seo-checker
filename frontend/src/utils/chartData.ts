import type { AuditRun } from '../types';
import { filterAuditsByRange, sortAuditsAscending, type RangeFilter } from './dateRange';

export type ScoreKey = 'performance_score' | 'accessibility_score' | 'best_practices_score' | 'seo_score';

export interface ScoreCategory {
  key: ScoreKey;
  label: string;
  lineStyle: 'solid' | 'dashed' | 'dotted' | 'thin';
}

export const SCORE_CATEGORIES: ScoreCategory[] = [
  { key: 'performance_score', label: 'Performance', lineStyle: 'solid' },
  { key: 'accessibility_score', label: 'Accessibility', lineStyle: 'dashed' },
  { key: 'best_practices_score', label: 'Best Practices', lineStyle: 'dotted' },
  { key: 'seo_score', label: 'SEO', lineStyle: 'thin' },
];

export interface ScorePoint {
  timestamp: number;
  value: number | null;
}

export function buildScoreSeries(audits: AuditRun[], range: RangeFilter, now: Date = new Date()): ScorePoint[][] {
  const doneAudits = sortAuditsAscending(filterAuditsByRange(audits, range, now)).filter(
    (audit) => audit.status === 'done',
  );

  return SCORE_CATEGORIES.map((category) =>
    doneAudits.map((audit) => ({
      timestamp: new Date(audit.triggered_at).getTime(),
      value: audit[category.key],
    })),
  );
}
