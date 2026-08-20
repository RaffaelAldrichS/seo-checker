export interface MonitorUrl {
  id: string;
  label: string;
  url: string;
  check_interval_minutes: number;
  is_active: boolean;
  last_audit_at: string | null;
  created_at: string;
  updated_at: string;
  audit_runs?: AuditRun[];
}

export interface AuditRun {
  id: string;
  url_id: string;
  strategy: 'mobile' | 'desktop';
  triggered_at: string;
  performance_score: number | null;
  accessibility_score: number | null;
  best_practices_score: number | null;
  seo_score: number | null;
  lcp: number | null;
  cls: number | null;
  tbt: number | null;
  inp: number | null;
  ttfb: number | null;
  fcp: number | null;
  raw_json?: any;
  source: string;
  status: 'pending' | 'running' | 'done' | 'failed';
  error_message: string | null;
  created_at: string;
  url?: { id: string; label: string; url: string };
}

export interface CreateUrlPayload {
  label: string;
  url: string;
  check_interval_minutes: number;
  is_active?: boolean;
}
