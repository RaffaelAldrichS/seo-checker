// Score semantics per DESIGN.md §6:
//   <50  POOR (red) · 50-89  WATCH / NEEDS IMPROVEMENT (warning) · 90+  GOOD (green)
// Single source of truth for thresholds, status words and colors.

export type ScoreStatus = 'PENDING' | 'GOOD' | 'WATCH' | 'POOR';

export function scoreStatus(score: number | null | undefined): ScoreStatus {
  if (score === null || score === undefined) return 'PENDING';
  if (score >= 90) return 'GOOD';
  if (score >= 50) return 'WATCH';
  return 'POOR';
}

export function scoreStatusLabel(score: number | null | undefined): string {
  const s = scoreStatus(score);
  if (s === 'WATCH') return 'NEEDS IMPROVEMENT';
  return s;
}

export function scoreTextClass(score: number | null | undefined): string {
  if (score === null || score === undefined) return 'text-text-muted';
  if (score >= 90) return 'text-status-good';
  if (score >= 50) return 'text-status-warning';
  return 'text-status-error';
}

export function scoreBarClass(score: number | null | undefined): string {
  if (score === null || score === undefined) return 'bg-surface-elevated';
  if (score >= 90) return 'bg-status-good';
  if (score >= 50) return 'bg-status-warning';
  return 'bg-status-error';
}