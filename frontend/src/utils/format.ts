import { format, formatDistanceToNow } from 'date-fns';

const MISSING = '—';

export function formatDuration(ms: number | null | undefined): string {
  if (ms === null || ms === undefined) return MISSING;
  if (ms >= 1000) return `${(ms / 1000).toFixed(2)}s`;
  return `${Math.round(ms)}ms`;
}

export function formatCls(cls: number | null | undefined): string {
  if (cls === null || cls === undefined) return MISSING;
  return cls.toFixed(3);
}

export function formatScore(score: number | null | undefined): string {
  if (score === null || score === undefined) return MISSING;
  return String(Number(score.toFixed(2)));
}

export function formatMs(ms: number | null | undefined): string {
  return formatDuration(ms);
}

// pct is in percentage units (e.g. 6.4). Signed like DESIGN.md §12: +6.4%, -15%.
export function formatPercent(pct: number | null | undefined): string {
  if (pct === null || pct === undefined) return MISSING;
  const sign = pct > 0 ? '+' : '';
  return `${sign}${Number(pct.toFixed(1))}%`;
}

export function formatAuditDate(createdAt: string | null | undefined): string {
  return formatTimestamp(createdAt, false);
}

export function formatTimestamp(value: string | number | Date | null | undefined, withSeconds = false): string {
  if (!value) return MISSING;
  return format(new Date(value), withSeconds ? 'dd MMM yyyy · HH:mm:ss' : 'dd MMM yyyy · HH:mm');
}

export function formatShortDate(value: string | number | Date): string {
  return format(new Date(value), 'dd MMM');
}

export function formatRelative(value: string | null | undefined): string {
  if (!value) return MISSING;
  return formatDistanceToNow(new Date(value), { addSuffix: true });
}
