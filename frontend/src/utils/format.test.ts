import { describe, it, expect } from 'vitest';
import { formatDuration, formatCls, formatScore } from './format';

describe('formatDuration', () => {
  it('formats sub-second values in milliseconds', () => {
    expect(formatDuration(142)).toBe('142ms');
  });

  it('formats second-scale values with two decimals and s unit', () => {
    expect(formatDuration(1820)).toBe('1.82s');
    expect(formatDuration(1000)).toBe('1.00s');
  });

  it('rounds fractional milliseconds to whole numbers', () => {
    expect(formatDuration(142.6)).toBe('143ms');
  });

  it('returns an em dash for null values', () => {
    expect(formatDuration(null)).toBe('—');
  });
});

describe('formatCls', () => {
  it('formats CLS to three decimals', () => {
    expect(formatCls(0.031)).toBe('0.031');
    expect(formatCls(0.2)).toBe('0.200');
  });

  it('returns an em dash for null values', () => {
    expect(formatCls(null)).toBe('—');
  });
});

describe('formatScore', () => {
  it('returns a whole number score string', () => {
    expect(formatScore(94.2)).toBe('94');
    expect(formatScore(0)).toBe('0');
  });

  it('returns an em dash for null values', () => {
    expect(formatScore(null)).toBe('—');
  });
});
