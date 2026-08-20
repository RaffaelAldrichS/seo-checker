// @vitest-environment happy-dom
import { describe, it, expect, vi, beforeEach } from 'vitest';
import { mount, flushPromises } from '@vue/test-utils';

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
  useRoute: () => ({ params: { id: 'u1' } }),
}));

const fetchUrl = vi.fn();
const fetchAudits = vi.fn();
const triggerAudit = vi.fn();
const startPolling = vi.fn();
const stopAllPolling = vi.fn();

const urlState = {
  currentUrl: {
    id: 'u1',
    label: 'Example',
    url: 'https://example.com',
    check_interval_minutes: 1440,
    last_audit_at: null,
  },
  loading: false,
  error: null,
  fetchUrl,
};

vi.mock('../stores/urlStore', () => ({
  useUrlStore: () => urlState,
}));

vi.mock('../stores/auditStore', () => ({
  useAuditStore: () => ({
    audits: [],
    currentAudit: null,
    loading: false,
    error: null,
    fetchAudits,
    triggerAudit,
    startPolling,
    stopAllPolling,
  }),
}));

import UrlDetailPage from './UrlDetailPage.vue';

describe('UrlDetailPage Check Now feedback', () => {
  const apiError = (message: string) =>
    Object.assign(new Error('Request failed'), { response: { data: { error: message } } });

  beforeEach(() => {
    triggerAudit.mockReset();
    startPolling.mockReset();
    fetchUrl.mockReset();
    fetchAudits.mockReset();
    stopAllPolling.mockReset();
  });

  const clickCheckNow = async (wrapper: any) => {
    const btn = wrapper.findAll('button').find((b: any) => b.text().includes('Check Now'));
    expect(btn).toBeTruthy();
    await btn!.trigger('click');
    await flushPromises();
  };

  it('shows the backend reason when trigger is rejected with 409/429 payload', async () => {
    triggerAudit.mockRejectedValueOnce(apiError('an audit for this URL is already pending or running'));
    const wrapper = mount(UrlDetailPage, { attachTo: document.body });
    await flushPromises();

    await clickCheckNow(wrapper);

    expect(wrapper.text()).toContain('already pending or running');
    wrapper.unmount();
  });

  it('shows fallback message on network/timeout failure (no response)', async () => {
    triggerAudit.mockRejectedValueOnce(new Error('Network Error'));
    const wrapper = mount(UrlDetailPage, { attachTo: document.body });
    await flushPromises();

    await clickCheckNow(wrapper);

    expect(wrapper.text()).toContain('Failed to trigger audit');
    wrapper.unmount();
  });

  it('clears a previous error and starts polling for both runs on success', async () => {
    triggerAudit.mockRejectedValueOnce(apiError('already pending or running'));
    const wrapper = mount(UrlDetailPage, { attachTo: document.body });
    await flushPromises();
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
