<template>
  <div class="mx-auto max-w-4xl px-4 py-8">
    <h1 class="mb-6 text-2xl font-bold text-gray-900">每日简报</h1>

    <div v-if="pending" class="space-y-4">
      <div v-for="i in 5" :key="i" class="h-20 animate-pulse rounded-xl bg-gray-100"></div>
    </div>

    <div v-else-if="error" class="rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-600">
      加载简报列表失败
    </div>

    <div v-else-if="briefs.length === 0" class="rounded-xl border border-gray-200 bg-gray-50 p-8 text-center text-sm text-gray-500">
      暂无简报记录
    </div>

    <div v-else class="space-y-3">
      <NuxtLink
        v-for="brief in briefs"
        :key="brief.id"
        :to="`/briefs/${brief.date}`"
        class="block rounded-xl border border-gray-200 bg-white p-4 transition-shadow hover:shadow-md"
      >
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-2">
            <span class="text-lg">📋</span>
            <span class="font-medium text-gray-900">{{ brief.date }}</span>
            <span
              class="rounded-full px-2 py-0.5 text-xs font-medium"
              :class="statusClass(brief.status)"
            >{{ statusLabel(brief.status) }}</span>
          </div>
          <span class="text-sm text-gray-400">&raquo;</span>
        </div>
        <p v-if="brief.content" class="mt-2 line-clamp-2 text-sm text-gray-500">
          {{ stripMarkdown(brief.content).slice(0, 120) }}...
        </p>
        <p v-else-if="brief.status === 'generating'" class="mt-2 text-sm text-blue-500">生成中...</p>
        <p v-else-if="brief.status === 'failed'" class="mt-2 text-sm text-red-400">生成失败</p>
      </NuxtLink>

      <UiPagination
        :page="page"
        :total-pages="Math.ceil(total / pageSize)"
        @update:page="onPageChange"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useAsyncData } from 'nuxt/app'
import { useBrief } from '~/composables/useBrief'
import type { Brief } from '~/types'

const { getBriefs } = useBrief()
const page = ref(1)
const pageSize = 20

const { data: response, pending, error, refresh } = await useAsyncData('briefs-list', () =>
  getBriefs({ page: page.value, page_size: pageSize }).then(r => r.data)
)
const briefs = computed<Brief[]>(() => response.value?.items ?? [])
const total = computed(() => response.value?.total ?? 0)

function onPageChange(newPage: number) {
  page.value = newPage
  refresh()
}

function statusClass(status: string) {
  switch (status) {
    case 'succeeded': return 'bg-green-100 text-green-700'
    case 'generating': return 'bg-blue-100 text-blue-700'
    case 'failed': return 'bg-red-100 text-red-700'
    default: return 'bg-gray-100 text-gray-700'
  }
}

function statusLabel(status: string) {
  switch (status) {
    case 'succeeded': return '已生成'
    case 'generating': return '生成中'
    case 'failed': return '失败'
    default: return status
  }
}

function stripMarkdown(md: string): string {
  return md.replace(/[#*>`\[\]]/g, '').replace(/\n+/g, ' ').trim()
}
</script>
