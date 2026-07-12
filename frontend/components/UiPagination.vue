<template>
  <div v-if="totalPages > 1" class="flex items-center justify-center gap-1">
    <button
      :disabled="page <= 1"
      class="btn-page"
      @click="go(page - 1)"
    >
      <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
      </svg>
    </button>

    <template v-for="p in visiblePages" :key="p">
      <span v-if="p === '...'" class="px-2 text-gray-400">...</span>
      <button
        v-else
        :class="p === page ? 'btn-page-active' : 'btn-page'"
        @click="go(p)"
      >
        {{ p }}
      </button>
    </template>

    <button
      :disabled="page >= totalPages"
      class="btn-page"
      @click="go(page + 1)"
    >
      <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
      </svg>
    </button>
  </div>
</template>

<script setup lang="ts">
const props = defineProps<{
  page: number
  totalPages: number
}>()

const emit = defineEmits<{
  'update:page': [value: number]
}>()

function go(p: number) {
  if (p >= 1 && p <= props.totalPages) {
    emit('update:page', p)
  }
}

const visiblePages = computed(() => {
  const total = props.totalPages
  const current = props.page
  if (total <= 7) return Array.from({ length: total }, (_, i) => i + 1)

  const pages: (number | string)[] = [1]
  if (current > 3) pages.push('...')

  const start = Math.max(2, current - 1)
  const end = Math.min(total - 1, current + 1)
  for (let i = start; i <= end; i++) pages.push(i)

  if (current < total - 2) pages.push('...')
  pages.push(total)

  return pages
})
</script>

<style scoped>
.btn-page {
  @apply inline-flex items-center justify-center w-8 h-8 rounded-lg text-sm
         text-gray-600 hover:bg-gray-100 disabled:opacity-40 disabled:cursor-not-allowed
         transition-colors border border-gray-200 bg-white;
}
.btn-page-active {
  @apply inline-flex items-center justify-center w-8 h-8 rounded-lg text-sm
         bg-primary-50 text-primary-700 border-primary-200 font-medium;
}
</style>
