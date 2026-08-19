// @vitest-environment happy-dom
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { createPinia, setActivePinia } from 'pinia';

vi.mock('../api/audits', () => ({
  auditApi: {
    getAudit: vi.fn(),
  },
}));

import { auditApi } from '../api/audits';
import { useAuditStore } from './auditStore';

describe('auditStore polling', () => {
  beforeEach(() => {
    setActivePinia(createPinia());
    vi.useFakeTimers();
    (auditApi.getAudit as any).mockReset();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('polls with light=true (no raw_json payload) and stops once done', async () => {
    const store = useAuditStore();
    (auditApi.getAudit as any)
      .mockResolvedValueOnce({ id: 'a1', status: 'running' })
      .mockResolvedValueOnce({ id: 'a1', status: 'done' });

    store.startPolling('a1');
    await vi.advanceTimersByTimeAsync(0);

    // First poll must be the lightweight read.
    expect(auditApi.getAudit).toHaveBeenCalledWith('a1', true);
    expect(auditApi.getAudit).toHaveBeenCalledTimes(1);

    // Second scheduled poll (after 3s) observes done -> polling stops.
    await vi.advanceTimersByTimeAsync(3000);
    expect(auditApi.getAudit).toHaveBeenCalledTimes(2);

    // No further polls after completion.
    await vi.advanceTimersByTimeAsync(9000);
    expect(auditApi.getAudit).toHaveBeenCalledTimes(2);
  });

  it('keeps polling while running and never schedules a third timer after stop', async () => {
    const store = useAuditStore();
    (auditApi.getAudit as any)
      .mockResolvedValue({ id: 'a1', status: 'running' });

    store.startPolling('a1');
    await vi.advanceTimersByTimeAsync(0);
    await vi.advanceTimersByTimeAsync(3000);
    await vi.advanceTimersByTimeAsync(3000);

    expect(auditApi.getAudit).toHaveBeenCalledTimes(3);
    store.stopPolling('a1');

    await vi.advanceTimersByTimeAsync(9000);
    expect(auditApi.getAudit).toHaveBeenCalledTimes(3);
  });
});
