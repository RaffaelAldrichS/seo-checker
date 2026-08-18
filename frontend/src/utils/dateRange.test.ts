import { describe, it, expect } from 'vitest';
import { filterAuditsByRange, sortAuditsAscending, RANGE_OPTIONS } from './dateRange';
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

const now = new Date('2026-08-18T12:00:00Z');

describe('filterAuditsByRange', () => {
  const audits = [
    makeAudit({ triggered_at: '2026-08-17T12:00:00Z' }), // 1 day ago
    makeAudit({ triggered_at: '2026-08-01T12:00:00Z' }), // 17 days ago
    makeAudit({ triggered_at: '2026-01-01T12:00:00Z' }), // 7+ months ago
  ];

  it('keeps every audit when range is "all"', () => {
    expect(filterAuditsByRange(audits, 'all', now)).toHaveLength(3);
  });

  it('keeps only audits within 7 days', () => {
    const result = filterAuditsByRange(audits, '7d', now);
    expect(result).toHaveLength(1);
    expect(result[0].triggered_at).toBe('2026-08-17T12:00:00Z');
  });

  it('keeps only audits within 30 days', () => {
    const result = filterAuditsByRange(audits, '30d', now);
    expect(result).toHaveLength(2);
  });

  it('treats a boundary timestamp exactly at cutoff as in-range', () => {
    const boundary = makeAudit({ triggered_at: '2026-08-11T12:00:00Z' }); // exactly 7d before now
    expect(filterAuditsByRange([boundary], '7d', now)).toHaveLength(1);
  });

  it('does not mutate the input array', () => {
    const original = audits.length;
    filterAuditsByRange(audits, '30d', now);
    expect(audits).toHaveLength(original);
  });
});

describe('sortAuditsAscending', () => {
  it('orders audits oldest first by triggered_at', () => {
    const newest = makeAudit({ triggered_at: '2026-08-17T12:00:00Z' });
    const oldest = makeAudit({ triggered_at: '2026-08-01T12:00:00Z' });
    const middle = makeAudit({ triggered_at: '2026-08-10T12:00:00Z' });
    const result = sortAuditsAscending([newest, oldest, middle]);
    expect(result.map((a) => a.triggered_at)).toEqual([
      '2026-08-01T12:00:00Z',
      '2026-08-10T12:00:00Z',
      '2026-08-17T12:00:00Z',
    ]);
  });

  it('does not mutate the input array', () => {
    const input = [makeAudit({ triggered_at: '2026-08-17T12:00:00Z' }), makeAudit({ triggered_at: '2026-08-01T12:00:00Z' })];
    const original = [...input];
    sortAuditsAscending(input);
    expect(input).toEqual(original);
  });
});

describe('RANGE_OPTIONS', () => {
  it('exposes 7d, 30d and all options with labels', () => {
    expect(RANGE_OPTIONS).toEqual([
      { value: '7d', label: '7 Days' },
      { value: '30d', label: '30 Days' },
      { value: 'all', label: 'All' },
    ]);
  });
});
