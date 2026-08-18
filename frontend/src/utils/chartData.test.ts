import { describe, it, expect } from 'vitest';
import { buildScoreSeries, SCORE_CATEGORIES } from './chartData';
import type { AuditRun } from '../types';

function makeAudit(overrides: Partial<AuditRun> & { triggered_at: string }): AuditRun {
  return {
    id: 'id',
    url_id: 'url',
    performance_score: null,
    accessibility_score: null,
    best_practices_score: null,
    seo_score: null,
    lcp: null,
    cls: null,
    tbt: null,
    inp: null,
    ttfb: null,
    fcp: null,
    source: 'manual',
    status: 'done',
    error_message: null,
    created_at: overrides.triggered_at,
    ...overrides,
  };
}

describe('SCORE_CATEGORIES', () => {
  it('defines the four Lighthouse categories with distinct line styles', () => {
    expect(SCORE_CATEGORIES).toHaveLength(4);
    expect(SCORE_CATEGORIES.map((c) => c.key)).toEqual([
      'performance_score',
      'accessibility_score',
      'best_practices_score',
      'seo_score',
    ]);
    const styles = new Set(SCORE_CATEGORIES.map((c) => c.lineStyle));
    expect(styles.size).toBe(4);
  });
});

describe('buildScoreSeries', () => {
  const audits = [
    makeAudit({ triggered_at: '2026-08-10T12:00:00Z', performance_score: 40, accessibility_score: 60 }),
    makeAudit({ triggered_at: '2026-08-17T12:00:00Z', performance_score: 94, accessibility_score: 72 }),
  ];

  it('returns one series per category', () => {
    const series = buildScoreSeries(audits, 'all');
    expect(series).toHaveLength(4);
  });

  it('maps each done audit to a point with timestamp and score for its category', () => {
    const [perf] = buildScoreSeries(audits, 'all');
    expect(perf).toEqual([
      { timestamp: new Date('2026-08-10T12:00:00Z').getTime(), value: 40 },
      { timestamp: new Date('2026-08-17T12:00:00Z').getTime(), value: 94 },
    ]);
  });

  it('orders points oldest first regardless of input order', () => {
    const [perf] = buildScoreSeries([audits[1], audits[0]], 'all');
    expect(perf[0].value).toBe(40);
    expect(perf[1].value).toBe(94);
  });

  it('excludes audits that are not done', () => {
    const pending = makeAudit({ triggered_at: '2026-08-15T12:00:00Z', performance_score: 88, status: 'pending' });
    const failed = makeAudit({ triggered_at: '2026-08-16T12:00:00Z', performance_score: 55, status: 'failed' });
    const [perf] = buildScoreSeries([pending, failed, audits[0]], 'all');
    expect(perf).toHaveLength(1);
  });

  it('keeps a null score as null so charts can gap the line', () => {
    const partial = makeAudit({ triggered_at: '2026-08-12T12:00:00Z', performance_score: null, accessibility_score: 80 });
    const [perf, acc] = buildScoreSeries([partial], 'all');
    expect(perf[0].value).toBeNull();
    expect(acc[0].value).toBe(80);
  });

  it('respects the date range filter', () => {
    const now = new Date('2026-08-18T12:00:00Z');
    const series = buildScoreSeries(audits, '7d', now);
    const [perf] = series;
    expect(perf).toHaveLength(1);
    expect(perf[0].value).toBe(94);
  });
});
