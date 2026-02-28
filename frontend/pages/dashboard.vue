<template>
  <div class="min-h-screen bg-slate-50">
    <!-- Topbar -->
    <header class="sticky top-0 z-10 border-b bg-white/80 backdrop-blur">
      <div class="mx-auto flex max-w-6xl items-center justify-between px-6 py-4">
        <div class="flex items-center gap-3">
          <div class="h-9 w-9 rounded-xl bg-slate-900 text-white grid place-items-center font-bold">D</div>
          <div>
            <p class="text-sm text-slate-500">DurianPay</p>
            <h1 class="text-lg font-semibold text-slate-900">Payments CMS</h1>
          </div>
        </div>

        <div class="flex items-center gap-3">
          <div class="hidden sm:block text-right">
            <p class="text-sm font-medium text-slate-900">{{ auth.email }}</p>
            <p class="text-xs text-slate-500 capitalize">{{ auth.role }}</p>
          </div>
          <button
            class="rounded-xl border border-slate-200 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50"
            @click="logout"
          >
            Logout
          </button>
        </div>
      </div>
    </header>

    <!-- Content -->
    <main class="mx-auto max-w-6xl px-6 py-6">
      <div class="flex flex-col gap-2 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h2 class="text-2xl font-semibold text-slate-900">Payments</h2>
          <p class="text-sm text-slate-500">Monitor and manage transactions</p>
        </div>

        <div class="flex gap-2">
          <button
            class="rounded-xl bg-slate-900 px-4 py-2 text-sm font-medium text-white hover:bg-slate-800 disabled:opacity-60"
            @click="refresh"
            :disabled="payments.loading"
          >
            {{ payments.loading ? 'Refreshing…' : 'Refresh' }}
          </button>
        </div>
      </div>

      <!-- Summary cards -->
      <div class="mt-6 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <SummaryWidget title="Total Payments" :value="payments.summary.total" />
        <SummaryWidget title="Completed" :value="payments.summary.completed" tone="success" />
        <SummaryWidget title="Processing" :value="payments.summary.processing" tone="warning" />
        <SummaryWidget title="Failed" :value="payments.summary.failed" tone="danger" />
      </div>

      <!-- Filters + Table -->
      <div class="mt-6 rounded-2xl border border-slate-200 bg-white shadow-sm">
        <div class="flex flex-col gap-3 border-b border-slate-200 p-4 sm:flex-row sm:items-center sm:justify-between">
          <div class="flex items-center gap-3">
            <h3 class="font-semibold text-slate-900">Transactions</h3>
            <span class="rounded-full bg-slate-100 px-2.5 py-1 text-xs text-slate-600">
              {{ payments.items.length }} records
            </span>
          </div>

          <div class="flex flex-col gap-2 sm:flex-row sm:items-center">
            <StatusFilter v-model="payments.status" />
          </div>
        </div>

        <div class="p-4">
          <p v-if="payments.error" class="mb-3 rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700">
            {{ payments.error }}
          </p>

          <PaymentsTable :items="payments.items" :loading="payments.loading" />
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import { usePaymentsStore } from '~/stores/payments'

const auth = useAuthStore()
const payments = usePaymentsStore()

onMounted(async () => {
  if (import.meta.client && !auth.token) auth.hydrate()
  await payments.fetch()
})

watch(() => payments.status, async () => {
  await payments.fetch()
})

async function refresh() {
  await payments.fetch()
}

async function logout() {
  auth.logout()
  await navigateTo('/login')
}
</script>