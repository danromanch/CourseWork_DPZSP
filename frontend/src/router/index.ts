import { createRouter, createWebHistory } from 'vue-router'
import { useAuth } from '../stores/auth'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', component: () => import('../views/LandingView.vue') },
    { path: '/catalog', component: () => import('../views/CatalogView.vue') },
    { path: '/book/:kind/:id', component: () => import('../views/BookView.vue'), props: true },
    { path: '/membership/:id', component: () => import('../views/MembershipCheckoutView.vue'), props: true, meta: { auth: true } },
    { path: '/checkout', component: () => import('../views/CheckoutView.vue'), meta: { auth: true } },
    { path: '/login', component: () => import('../views/LoginView.vue') },
    { path: '/cabinet', component: () => import('../views/CabinetView.vue'), meta: { auth: true } },
    { path: '/admin', component: () => import('../views/AdminView.vue'), meta: { auth: true, admin: true } },
  ],
})

router.beforeEach(async (to) => {
  const auth = useAuth()
  if (!auth.user) await auth.load()
  if (to.meta.auth && !auth.isAuthed) return { path: '/login', query: { next: to.fullPath } }
  if (to.meta.admin && !auth.isAdmin) return '/'
  return true
})

export default router
