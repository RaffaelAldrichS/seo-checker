import { describe, it, expect } from 'vitest';
import { formatAuditDate } from './format';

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