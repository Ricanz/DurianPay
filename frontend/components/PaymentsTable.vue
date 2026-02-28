<template>
  <div class="overflow-hidden rounded-2xl border border-slate-200">
    <div class="overflow-auto">
      <table class="min-w-full text-left text-sm">
        <thead class="bg-slate-50 text-slate-600">
          <tr>
            <th class="px-4 py-3 font-medium">Payment ID</th>
            <th class="px-4 py-3 font-medium">Merchant Name</th>
            <th class="px-4 py-3 font-medium">Date</th>
            <th class="px-4 py-3 font-medium text-right">Amount</th>
            <th class="px-4 py-3 font-medium">Status</th>
          </tr>
        </thead>

        <tbody class="divide-y divide-slate-200 bg-white">
          <tr v-if="loading">
            <td colspan="5" class="px-4 py-10 text-center text-slate-500">Loading payments…</td>
          </tr>

          <tr v-for="p in items" :key="p.id" class="hover:bg-slate-50">
            <td class="px-4 py-3 font-mono text-xs text-slate-700">{{ p.id }}</td>
            <td class="px-4 py-3 text-slate-900">{{ p.merchant_name }}</td>
            <td class="px-4 py-3 text-slate-700">{{ formatDate(p.created_at) }}</td>
            <td class="px-4 py-3 text-right font-medium text-slate-900">{{ formatAmount(p.amount) }}</td>
            <td class="px-4 py-3">
              <span class="inline-flex items-center rounded-full px-2.5 py-1 text-xs font-medium" :class="statusClass(p.status)">
                {{ p.status }}
              </span>
            </td>
          </tr>

          <tr v-if="!loading && items.length === 0">
            <td colspan="5" class="px-4 py-10 text-center text-slate-500">No payments found.</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
type Status = 'completed' | 'processing' | 'failed'
defineProps<{ items: any[]; loading: boolean }>()

function formatDate(v: string) {
  const d = new Date(v)
  return isNaN(d.getTime()) ? v : d.toLocaleString()
}

function formatAmount(v: number) {
  return new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR' }).format(v)
}

function statusClass(s: Status) {
  if (s === 'completed') return 'bg-emerald-50 text-emerald-700'
  if (s === 'processing') return 'bg-amber-50 text-amber-700'
  return 'bg-rose-50 text-rose-700'
}
</script>