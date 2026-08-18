const MISSING = '—';

export function formatDuration(ms: number | null): string {
  if (ms === null || ms === undefined) return MISSING;
  if (ms >= 1000) return `${(ms / 1000).toFixed(2)}s`;
  return `${Math.round(ms)}ms`;
}

export function formatCls(cls: number | null): string {
  if (cls === null || cls === undefined) return MISSING;
  return cls.toFixed(3);
}

export function formatScore(score: number | null): string {
  if (score === null || score === undefined) return MISSING;
  return String(Math.round(score));
}
