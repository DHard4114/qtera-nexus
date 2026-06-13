import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/modules/auth/store/auth.store'

export const router = createRouter({
  history: createWebHistory(),
  scrollBehavior: () => ({ top: 0 }),
  routes: [
    {
      path: '/login',
      component: () => import('@/modules/auth/pages/LoginPage.vue'),
      meta: { guest: true },
    },
    {
      path: '/register',
      component: () => import('@/modules/auth/pages/RegisterPage.vue'),
      meta: { guest: true },
    },
    {
      path: '/',
      component: () => import('@/app/layouts/AppShell.vue'),
      meta: { requiresAuth: true },
      children: [
        { path: '',           redirect: '/dashboard' },
        { path: 'dashboard',  component: () => import('@/modules/dashboard/pages/DashboardPage.vue') },
        { path: 'projects',   component: () => import('@/modules/projects/pages/ProjectsPage.vue') },
        { path: 'projects/:id', component: () => import('@/modules/projects/pages/ProjectDetailPage.vue') },
        { path: 'tasks',      component: () => import('@/modules/tasks/pages/TasksPage.vue') },
        { path: 'tasks/:id',  component: () => import('@/modules/tasks/pages/TaskDetailPage.vue') },
        { path: 'profile',    component: () => import('@/modules/users/pages/ProfilePage.vue') },
        { path: 'settings',   component: () => import('@/modules/settings/pages/SettingsPage.vue') },
        { path: 'users',      component: () => import('@/modules/users/pages/UsersPage.vue') },
      ],
    },
    { path: '/:pathMatch(.*)*', component: () => import('@/modules/dashboard/pages/NotFoundPage.vue') },
  ],
})

router.beforeEach(async (to, _from, next) => {
  const auth = useAuthStore()
  if (to.meta.requiresAuth && !auth.isAuthenticated) return next('/login')
  if (to.meta.guest && auth.isAuthenticated) return next('/dashboard')
  if (auth.isAuthenticated && !auth.user) {
    await auth.fetchMe().catch(() => {})
  }
  next()
})

export default router