// @vitest-environment happy-dom
import { describe, it, expect, vi, beforeEach } from 'vitest';
import { mount, flushPromises } from '@vue/test-utils';

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
  useRoute: () => ({ params: {} }),
}));

const fetchUrls = vi.fn();
const stopAllPolling = vi.fn();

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
    triggerAudit: vi.fn(),
    startPolling: vi.fn(),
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
});