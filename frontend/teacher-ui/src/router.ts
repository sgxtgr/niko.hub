import { createRouter, createWebHistory } from 'vue-router'
import type { Role } from '@/api/types'
import { useAuthStore } from '@/stores/auth'

declare module 'vue-router' {
  interface RouteMeta { roles?: Role[]; title?: string; public?: boolean }
}

export const homeFor = (role: Role | null): string =>
  role === 'admin' ? '/admin/users' : role === 'teacher' ? '/teacher/classes' : '/login'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: () => homeFor(useAuthStore().role) },
    { path: '/login', component: () => import('@/views/LoginView.vue'), meta: { public: true, title: 'Вход' } },
    { path: '/forbidden', component: () => import('@/views/ForbiddenView.vue'), meta: { title: 'Нет доступа' } },
    { path: '/teacher/classes', component: () => import('@/views/teacher/ClassesView.vue'), meta: { roles: ['teacher', 'admin'], title: 'Классы' } },
    { path: '/teacher/classes/:id', component: () => import('@/views/teacher/ClassDetailView.vue'), meta: { roles: ['teacher', 'admin'], title: 'Состав класса' } },
    { path: '/teacher/classes/:id/stats', component: () => import('@/views/teacher/StatsView.vue'), meta: { roles: ['teacher', 'admin'], title: 'Статистика класса' } },
    { path: '/teacher/review', component: () => import('@/views/teacher/ReviewView.vue'), meta: { roles: ['teacher', 'admin'], title: 'Проверка работ' } },
    { path: '/admin/users', component: () => import('@/views/admin/UsersView.vue'), meta: { roles: ['admin'], title: 'Пользователи' } },
    { path: '/admin/logs', component: () => import('@/views/admin/LogsView.vue'), meta: { roles: ['admin'], title: 'Журнал событий' } },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})

// Клиентская проверка роли — только удобство. Настоящий RBAC на сервере (403, AC-06).
router.beforeEach((to) => {
  const auth = useAuthStore()
  if (to.meta.public) return auth.isAuthenticated && to.path === '/login' ? homeFor(auth.role) : true
  if (!auth.isAuthenticated) return { path: '/login', query: { redirect: to.fullPath } }
  if (to.meta.roles && auth.role && !to.meta.roles.includes(auth.role)) return '/forbidden'
  return true
})

router.afterEach((to) => {
  document.title = `${to.meta.title ?? 'NIKO.hub'} — NIKO.hub`
})
