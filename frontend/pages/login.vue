<template>
  <div class="min-h-screen flex items-center justify-center p-6">
    <div class="w-full max-w-md rounded-2xl border p-6 shadow-sm">
      <h1 class="text-2xl font-semibold">Dashboard Login</h1>
      <p class="text-sm opacity-70 mt-1">Sign in to continue</p>

      <form class="mt-6 space-y-4" @submit.prevent="onSubmit">
        <div>
          <label class="text-sm">Email</label>
          <input v-model="email" type="email" class="mt-1 w-full rounded-xl border p-3" required />
        </div>
        <div>
          <label class="text-sm">Password</label>
          <input v-model="password" type="password" class="mt-1 w-full rounded-xl border p-3" required />
        </div>

        <p v-if="error" class="text-sm text-red-600">{{ error }}</p>

        <button class="w-full rounded-xl border p-3 font-medium" :disabled="loading">
          {{ loading ? 'Signing in…' : 'Sign in' }}
        </button>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
const api = useApi()
const auth = useAuthStore()

const email = ref('cs@test.com')
const password = ref('password')
const loading = ref(false)
const error = ref('')

async function onSubmit() {
  loading.value = true
  error.value = ''
  try {
    const res = await api('/dashboard/v1/auth/login', {
      method: 'POST',
      body: { email: email.value, password: password.value },
    }) as { email: string; role: 'cs'|'operation'; token: string }

    auth.setAuth({ token: res.token, role: res.role, email: res.email })
    await navigateTo('/dashboard')
  } catch (e: any) {
    error.value = e?.data?.message || 'Login failed'
  } finally {
    loading.value = false
  }
}
</script>