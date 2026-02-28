<template>
  <div class="inline-flex rounded-xl border border-slate-200 bg-slate-50 p-1">
    <button
      v-for="opt in options"
      :key="opt.value"
      class="rounded-lg px-3 py-2 text-sm font-medium transition"
      :class="modelValue === opt.value
        ? 'bg-white text-slate-900 shadow-sm'
        : 'text-slate-600 hover:text-slate-900'"
      @click="$emit('update:modelValue', opt.value)"
    >
      {{ opt.label }}
    </button>
  </div>
</template>

<script setup lang="ts">
defineProps<{ modelValue: '' | 'completed' | 'processing' | 'failed' }>()
defineEmits<{ (e: 'update:modelValue', v: '' | 'completed' | 'processing' | 'failed'): void }>()

const options = [
  { label: 'All', value: '' },
  { label: 'Completed', value: 'completed' },
  { label: 'Processing', value: 'processing' },
  { label: 'Failed', value: 'failed' },
]
</script>