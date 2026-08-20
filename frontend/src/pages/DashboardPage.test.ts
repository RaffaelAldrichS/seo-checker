// @vitest-environment happy-dom
import { describe, it, expect, vi, beforeEach } from 'vitest';
import { mount, flushPromises } from '@vue/test-utils';

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
  useRoute: () => ({ params: {} }),
}));

const fetchUrls = vi.fn();
const stopAllPolling = vi.fn();
const triggerAudit = vi.fn();
const startPolling = vi.fn();
const fetchHistoryBatch = vi.fn(() => Promise.resolve([]));

const urlState = {
  urls: [],
  loading: false,
  error: null,
  fetchUrls,
};

vi.mock('../stores/urlStore', () => ({
  useUrlStore: () => urlState,
}));

vi.mock('../stores/auditStore', () => ({
  useAuditStore: () => ({
    stopAllPolling,
    triggerAudit,
    startPolling,
    fetchHistoryBatch,
  }),
}));

import DashboardPage from './DashboardPage.vue';

describe('DashboardPage error state', () => {
  beforeEach(() => {
    urlState.urls = [];
    urlState.loading = false;
    urlState.error = null;
    fetchUrls.mockReset();
    stopAllPolling.mockReset();
    triggerAudit.mockReset();
    startPolling.mockReset();
    fetchHistoryBatch.mockResolvedValue([]);
  });

  it('renders error banner with retry when fetch fails', async () => {
    urlState.error = 'Failed to fetch URLs';
    const wrapper = mount(DashboardPage, { attachTo: document.body });

    expect(wrapper.text()).toContain('Failed to fetch URLs');
    expect(wrapper.text()).not.toContain('NO MONITORS YET');

    const retry = wrapper.findAll('button').find((b) => b.text().includes('Retry'));
    expect(retry).toBeTruthy();

    wrapper.unmount();
  });

  it('retry re-fetches the url list', async () => {
    urlState.error = 'Failed to fetch URLs';
    fetchUrls.mockResolvedValueOnce(undefined);
    const wrapper = mount(DashboardPage, { attachTo: document.body });

    const retry = wrapper.findAll('button').find((b) => b.text().includes('Retry'));
    await retry!.trigger('click');
    await flushPromises();

    expect(fetchUrls).toHaveBeenCalled();
    wrapper.unmount();
  });

  it('shows empty state only when there is no error', async () => {
    const wrapper = mount(DashboardPage, { attachTo: document.body });
    expect(wrapper.text()).toContain('NO MONITORS YET');
    expect(wrapper.text()).not.toContain('Failed to fetch');
    wrapper.unmount();
  });

  it('includes a zero performance score in the site-health aggregate', async () => {
    urlState.urls = [
      { id: 'u1', label: 'A', url: 'https://a.example.com', is_active: true, last_audit_at: null, audit_runs: [{ performance_score: 0 }] },
      { id: 'u2', label: 'B', url: 'https://b.example.com', is_active: true, last_audit_at: null, audit_runs: [{ performance_score: 100 }] },
    ];
    const wrapper = mount(DashboardPage, { attachTo: document.body });

    // Average of 0 and 100 is 50 — a truthy filter would wrongly drop the 0
    // and yield 100 instead.
    expect(wrapper.text()).toContain('50');
    wrapper.unmount();
  });
});

describe('DashboardPage Check Now feedback', () => {
  const sampleUrl = {
    id: 'u1',
    label: 'Example',
    url: 'https://example.com',
    is_active: true,
    last_audit_at: null,
    audit_runs: [],
  };

  const apiError = (message: string) =>
    Object.assign(new Error('Request failed'), { response: { data: { error: message } } });

  beforeEach(() => {
    urlState.urls = [sampleUrl];
    urlState.loading = false;
    urlState.error = null;
    triggerAudit.mockReset();
    startPolling.mockReset();
    fetchHistoryBatch.mockResolvedValue([]);
  });

  const clickCheckNow = async (wrapper: any) => {
    const btn = wrapper.findAll('button').find((b: any) => b.text().includes('Check Now'));
    expect(btn).toBeTruthy();
    await btn!.trigger('click');
    await flushPromises();
  };

  it('shows the backend reason when trigger is rejected with 409/429 payload', async () => {
    triggerAudit.mockRejectedValueOnce(apiError('an audit for this URL is already pending or running'));
    const wrapper = mount(DashboardPage, { attachTo: document.body });

    await clickCheckNow(wrapper);

    expect(wrapper.text()).toContain('already pending or running');
    wrapper.unmount();
  });

  it('shows fallback message on network/timeout failure (no response)', async () => {
    triggerAudit.mockRejectedValueOnce(new Error('Network Error'));
    const wrapper = mount(DashboardPage, { attachTo: document.body });

    await clickCheckNow(wrapper);

    expect(wrapper.text()).toContain('Failed to trigger audit');
    wrapper.unmount();
  });

  it('clears a previous error and starts polling for both runs on success', async () => {
    triggerAudit.mockRejectedValueOnce(apiError('already pending or running'));
    const wrapper = mount(DashboardPage, { attachTo: document.body });
    await clickCheckNow(wrapper);
    expect(wrapper.text()).toContain('already pending or running');

    triggerAudit.mockResolvedValueOnce([
      { id: 'audit-1', strategy: 'mobile' },
      { id: 'audit-2', strategy: 'desktop' },
    ]);
    await clickCheckNow(wrapper);

    expect(wrapper.text()).not.toContain('already pending or running');
    expect(startPolling).toHaveBeenCalledWith('audit-1', expect.any(Function));
    expect(startPolling).toHaveBeenCalledWith('audit-2', expect.any(Function));
    wrapper.unmount();
  });
});