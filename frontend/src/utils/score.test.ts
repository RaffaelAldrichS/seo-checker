import { describe, it, expect } from 'vitest';
import { scoreStatus, scoreStatusLabel, scoreTextClass, scoreBarClass } from './score';

describe('scoreStatus', () => {
  it('maps bands per DESIGN.md §6: <50 POOR · 50-89 WATCH · 90+ GOOD', () => {
    expect(scoreStatus(100)).toBe('GOOD');
    expect(scoreStatus(90)).toBe('GOOD');
    expect(scoreStatus(89.9)).toBe('WATCH');
    expect(scoreStatus(50)).toBe('WATCH');
    expect(scoreStatus(49.9)).toBe('POOR');
    expect(scoreStatus(0)).toBe('POOR');
  });

  it('treats missing scores as PENDING', () => {
    expect(scoreStatus(null)).toBe('PENDING');
    expect(scoreStatus(undefined)).toBe('PENDING');
  });
});

describe('scoreStatusLabel', () => {
  it('expands WATCH to the longer status vocabulary word', () => {
    expect(scoreStatusLabel(75)).toBe('NEEDS IMPROVEMENT');
    expect(scoreStatusLabel(100)).toBe('GOOD');
    expect(scoreStatusLabel(20)).toBe('POOR');
    expect(scoreStatusLabel(null)).toBe('PENDING');
  });
});

describe('scoreTextClass', () => {
  it('maps status to a text color utility', () => {
    expect(scoreTextClass(95)).toBe('text-status-good');
    expect(scoreTextClass(60)).toBe('text-status-warning');
    expect(scoreTextClass(30)).toBe('text-status-error');
    expect(scoreTextClass(null)).toBe('text-text-muted');
  });
});

describe('scoreBarClass', () => {
  it('maps status to a bar background utility', () => {
    expect(scoreBarClass(95)).toBe('bg-status-good');
    expect(scoreBarClass(60)).toBe('bg-status-warning');
    expect(scoreBarClass(30)).toBe('bg-status-error');
    expect(scoreBarClass(null)).toBe('bg-surface-elevated');
  });
});