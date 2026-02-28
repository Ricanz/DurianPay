import { useAuthStore } from "../stores/auth"


export const useApi = () => {
  const config = useRuntimeConfig()
  const auth = useAuthStore()

  return $fetch.create({
    baseURL: config.public.apiBase as string,
    onRequest({ options }) {
      if (auth.token) {
        options.headers = {
          ...(options.headers || {}),
          Authorization: `Bearer ${auth.token}`,
        }
      }
    },
  })
}