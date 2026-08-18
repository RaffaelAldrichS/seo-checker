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
    // Placeholders for Step 7
    {
      path: '/urls/:urlId/history',
      name: 'url-history',
      component: DashboardPage, // stub
    },
    {
      path: '/audits/:auditId',
      name: 'audit-detail',
      component: DashboardPage, // stub
    },
  ],
});

export default router;
