import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'dashboard',
      component: () => import('@/pages/DashboardPage.vue'),
      meta: { title: '首页', icon: 'house' as const },
    },
    {
      path: '/submit',
      name: 'submit',
      component: () => import('@/pages/SubmitPage.vue'),
      meta: { title: '提交合同', icon: 'upload' as const },
    },
    {
      path: '/contracts',
      name: 'contracts',
      component: () => import('@/pages/ContractsPage.vue'),
      meta: { title: '合同列表', icon: 'document' as const },
    },
    {
      path: '/queue',
      name: 'queue',
      component: () => import('@/pages/QueuePage.vue'),
      meta: { title: '待处理', icon: 'warn-triangle' as const },
    },
    {
      path: '/arbitration',
      name: 'arbitration',
      component: () => import('@/pages/ArbitrationPage.vue'),
      meta: { title: '仲裁工作台', icon: 'tickets' as const },
    },
    {
      path: '/knowledge',
      name: 'knowledge',
      component: () => import('@/pages/KnowledgePage.vue'),
      meta: { title: '知识库', icon: 'reading' as const },
    },
    {
      path: '/settings',
      name: 'settings',
      component: () => import('@/pages/SettingsPage.vue'),
      meta: { title: '系统设置', icon: 'setting' as const },
    },
  ],
  scrollBehavior(_to, _from, savedPosition) {
    return savedPosition || { top: 0 }
  },
})

router.beforeEach((to) => {
  const base = 'Aegis 合同审查工作台'
  const subtitle = to.meta?.title as string | undefined
  document.title = subtitle ? `${subtitle} · ${base}` : base
})

export default router
