<template>
  <div class="rounded-2xl border border-slate-200 bg-white p-4 shadow-sm">
    <p class="text-sm text-slate-500">{{ title }}</p>
    <div class="mt-2 flex items-end justify-between">
      <p class="text-3xl font-semibold text-slate-900">{{ value }}</p>
      <span
        v-if="tone"
        class="rounded-full px-2.5 py-1 text-xs font-medium"
        :class="toneClass"
      >
        {{ toneLabel }}
      </span>
    </div>
  </div>
</template>

<script setup lang="ts">
const props = defineProps<{
  title: string
  value: number
  tone?: 'success' | 'warning' | 'danger'
}>()

const toneClass = computed(() => {
  if (props.tone === 'success') return 'bg-emerald-50 text-emerald-700'
  if (props.tone === 'warning') return 'bg-amber-50 text-amber-700'
  if (props.tone === 'danger') return 'bg-rose-50 text-rose-700'
  return ''
})

const toneLabel = computed(() => {
  if (props.tone === 'success') return 'Healthy'
  if (props.tone === 'warning') return 'Attention'
  if (props.tone === 'danger') return 'Issue'
  return ''
})
</script>