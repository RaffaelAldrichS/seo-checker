import { createRouter, createWebHistory } from 'vue-router';
import DashboardPage from '../pages/DashboardPage.vue';

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'dashboard',
      component: DashboardPage,
    },
    {
      path: '/urls/new',
      name: 'add-monitor',
      component: () => import('../pages/AddUrlPage.vue'),
    },
    {
      path: '/urls/:id',
      name: 'url-detail',
      component: () => import('../pages/UrlDetailPage.vue'),
    },
    {
      path: '/urls/:urlId/history',
      name: 'url-history',
      component: () => import('../pages/AuditHistoryPage.vue'),
    },
    {
      path: '/audits/:auditId',
      name: 'audit-detail',
      component: () => import('../pages/AuditDetailPage.vue'),
    },
    {
      path: '/monitors',
      name: 'monitors',
      component: () => import('../pages/MonitorsPage.vue'),
    },
    {
      path: '/activity',
      name: 'activity',
      component: () => import('../pages/ActivityPage.vue'),
    },
    {
      path: '/settings',
      name: 'settings',
      component: () => import('../pages/SettingsPage.vue'),
    },
  ],
});

export default router;
