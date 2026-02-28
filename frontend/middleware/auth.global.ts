import { useAuthStore } from '~/stores/auth'

export default defineNuxtRouteMiddleware((to) => {
  const auth = useAuthStore()

  if (to.path === '/login') return

  if (import.meta.client && !auth.token) {
    auth.hydrate()
  }
  
  if (!auth.token) {
    return navigateTo('/login')
  }
})