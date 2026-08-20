import { describe, it, expect } from 'vitest';
import { formatAuditDate, formatScore, formatMs, formatCls, formatPercent, formatTimestamp, formatShortDate, formatRelative } from './format';

describe('formatAuditDate', () => {
  it('formats the created_at timestamp', () => {
    const local = new Date(2026, 7, 19, 3, 30); // 19 Aug 2026, local
    expect(formatAuditDate(local.toISOString())).toBe('19 Aug 2026 · 03:30');
  });

  it('returns dash when created_at is missing', () => {
    expect(formatAuditDate('')).toBe('—');
    expect(formatAuditDate(null)).toBe('—');
    expect(formatAuditDate(undefined)).toBe('—');
  });
});

describe('formatScore', () => {
  it('rounds fractional scores to 2 decimals, trimming trailing zeros', () => {
    expect(formatScore(57.99999999999999)).toBe('58');
    expect(formatScore(57.993)).toBe('57.99');
    expect(formatScore(57.999)).toBe('58');
    expect(formatScore(89.5)).toBe('89.5');
    expect(formatScore(57)).toBe('57');
  });

  it('returns dash when score is missing', () => {
    expect(formatScore(null)).toBe('—');
    expect(formatScore(undefined)).toBe('—');
  });
});

describe('formatMs', () => {
  it('delegates to formatDuration', () => {
    expect(formatMs(142)).toBe('142ms');
    expect(formatMs(1820)).toBe('1.82s');
    expect(formatMs(null)).toBe('—');
  });
});

describe('formatCls', () => {
  it('formats CLS to three decimals', () => {
    expect(formatCls(0.031)).toBe('0.031');
    expect(formatCls(0.1)).toBe('0.100');
    expect(formatCls(null)).toBe('—');
    expect(formatCls(undefined)).toBe('—');
  });
});

describe('formatPercent', () => {
  it('signs positive deltas with plus', () => {
    expect(formatPercent(6.4)).toBe('+6.4%');
    expect(formatPercent(0)).toBe('0%');
  });

  it('keeps the minus on negative deltas', () => {
    expect(formatPercent(-15)).toBe('-15%');
  });

  it('returns dash when missing', () => {
    expect(formatPercent(null)).toBe('—');
    expect(formatPercent(undefined)).toBe('—');
  });
});

describe('formatTimestamp', () => {
  it('formats with date and time', () => {
    const local = new Date(2026, 7, 18, 19, 21);
    expect(formatTimestamp(local.toISOString())).toBe('18 Aug 2026 · 19:21');
  });

  it('includes seconds when requested', () => {
    const local = new Date(2026, 7, 18, 19, 21, 42);
    expect(formatTimestamp(local.toISOString(), true)).toBe('18 Aug 2026 · 19:21:42');
  });

  it('returns dash when missing', () => {
    expect(formatTimestamp('')).toBe('—');
    expect(formatTimestamp(null)).toBe('—');
  });
});

describe('formatShortDate', () => {
  it('formats as dd MMM', () => {
    const local = new Date(2026, 7, 18);
    expect(formatShortDate(local)).toBe('18 Aug');
  });
});

describe('formatRelative', () => {
  it('renders a relative time with suffix', () => {
    const fourMinAgo = new Date(Date.now() - 4 * 60 * 1000);
    expect(formatRelative(fourMinAgo.toISOString())).toBe('4 minutes ago');
  });

  it('returns dash when missing', () => {
    expect(formatRelative(null)).toBe('—');
    expect(formatRelative(undefined)).toBe('—');
  });
});