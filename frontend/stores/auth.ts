import { defineStore } from 'pinia'

type Role = 'cs' | 'operation' | ''

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: useCookie<string>('token').value || '',
    role: useCookie<string>('role').value as any || '',
    email: useCookie<string>('email').value || '',
  }),
  actions: {
    setAuth(payload: { token: string; role: any; email: string }) {
      useCookie('token').value = payload.token
      useCookie('role').value = payload.role
      useCookie('email').value = payload.email

      this.token = payload.token
      this.role = payload.role
      this.email = payload.email
    },
    logout() {
      useCookie('token').value = ''
      useCookie('role').value = ''
      useCookie('email').value = ''

      this.token = ''
      this.role = '' as any
      this.email = ''
    },
  },
})