import { createRouter, createWebHistory } from 'vue-router'
import { toast } from 'vue-sonner'

import { useSessionStore } from '@/stores/session'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: '/cadeaux' },
    {
      path: '/cadeaux',
      name: 'gifts',
      component: () => import('@/views/GiftsView.vue'),
      meta: { title: 'Cadeaux' },
    },
    {
      path: '/idees',
      name: 'ideas',
      component: () => import('@/views/IdeasView.vue'),
      meta: { title: 'Idées cadeaux' },
    },
    {
      path: '/frais',
      name: 'expenses',
      component: () => import('@/views/ExpensesView.vue'),
      meta: { title: 'Frais annexes' },
    },
    {
      path: '/recap',
      name: 'recap',
      component: () => import('@/views/RecapView.vue'),
      meta: { title: 'Récapitulatif' },
    },
    {
      path: '/repas',
      name: 'meals',
      component: () => import('@/views/MealsView.vue'),
      meta: { title: 'Repas' },
    },
    {
      path: '/famille',
      name: 'family',
      component: () => import('@/views/FamilyView.vue'),
      meta: { title: 'Famille', requiresAdmin: true },
    },
    { path: '/:pathMatch(.*)*', redirect: '/cadeaux' },
  ],
  scrollBehavior() {
    return { top: 0 }
  },
})

router.beforeEach(async (to) => {
  const session = useSessionStore()
  try {
    await session.load()
  } catch {
    // The error is surfaced by the shell; keep the navigation usable.
  }

  if (!session.me) {
    const redirect = encodeURIComponent(to.fullPath)
    window.location.assign(`/auth/login?redirect=${redirect}`)
    return false
  }

  if (to.meta.requiresAdmin && !session.isAdmin) {
    toast.error('Cet espace est réservé aux administrateurs.')
    return { name: 'gifts' }
  }
  return true
})

router.afterEach((to) => {
  const title = typeof to.meta.title === 'string' ? to.meta.title : ''
  document.title = title ? `${title} · Xmascount` : 'Xmascount'
})

export default router
