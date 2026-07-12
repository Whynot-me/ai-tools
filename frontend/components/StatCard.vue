<template>
  <div class="rounded-xl border border-gray-200 bg-white p-5 transition-all hover:shadow-sm">
    <div class="flex items-center gap-3">
      <div class="flex h-10 w-10 items-center justify-center rounded-lg" :class="colorClass">
        <component :is="iconComponent" class="h-5 w-5" />
      </div>
      <div>
        <p class="text-2xl font-bold text-gray-900">{{ value }}</p>
        <p class="text-sm text-gray-500">{{ label }}</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { h } from 'vue'

const props = defineProps<{
  label: string
  value: string | number
  icon: string
  color: 'primary' | 'green' | 'amber' | 'blue'
}>()

const colorMap: Record<string, string> = {
  primary: 'bg-primary-50 text-primary-600',
  green: 'bg-green-50 text-green-600',
  amber: 'bg-amber-50 text-amber-600',
  blue: 'bg-blue-50 text-blue-600',
}

const colorClass = computed(() => colorMap[props.color])

const iconComponent = computed(() => {
  const icons: Record<string, () => any> = {
    news: () => h('svg', { fill: 'none', stroke: 'currentColor', viewBox: '0 0 24 24', innerHTML: '<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 20H5a2 2 0 01-2-2V6a2 2 0 012-2h10a2 2 0 012 2v1m2 13a2 2 0 01-2-2V7m2 13a2 2 0 002-2V9a2 2 0 00-2-2h-2m-4-3H9M7 16h6M7 8h6v4H7V8z" />' }),
    project: () => h('svg', { fill: 'none', stroke: 'currentColor', viewBox: '0 0 24 24', innerHTML: '<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 7v10a2 2 0 002 2h14a2 2 0 002-2V9a2 2 0 00-2-2h-6l-2-2H5a2 2 0 00-2 2z" />' }),
    clock: () => h('svg', { fill: 'none', stroke: 'currentColor', viewBox: '0 0 24 24', innerHTML: '<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />' }),
    check: () => h('svg', { fill: 'none', stroke: 'currentColor', viewBox: '0 0 24 24', innerHTML: '<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />' }),
  }
  return icons[props.icon] || icons.check
})
</script>
