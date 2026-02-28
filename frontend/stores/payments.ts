import { defineStore } from 'pinia'

export type PaymentStatus = 'completed' | 'processing' | 'failed'
export type Payment = {
  id: string
  merchant_name: string
  created_at: string
  amount: number
  status: PaymentStatus
}

export const usePaymentsStore = defineStore('payments', {
  state: () => ({
    items: [] as Payment[],
    status: '' as '' | PaymentStatus,
    loading: false,
    error: '' as string,
  }),
  getters: {
    summary(state) {
      const total = state.items.length
      const by = { completed: 0, processing: 0, failed: 0 }
      for (const p of state.items) by[p.status]++
      return { total, ...by }
    },
  },
  actions: {
    async fetch() {
      const api = useApi()
      this.loading = true
      this.error = ''

      try {
        const q = this.status ? `?status=${this.status}` : ''
        const res = await api(`/dashboard/v1/payments${q}`) as any

        const raw = Array.isArray(res?.payments) ? res.payments : []

        this.items = raw.map((p: any) => ({
          id: String(p.id ?? ''),
          merchant_name: String(p.merchant ?? '-'),
          created_at: String(p.created_at ?? ''),
          amount: Number(p.amount ?? 0),
          status: String(p.status ?? '').toLowerCase() as PaymentStatus,
        }))
      } catch (e: any) {
        this.error = e?.data?.message || e?.message || 'Failed to fetch payments'
        this.items = []
      } finally {
        this.loading = false
      }
    },
  },
})