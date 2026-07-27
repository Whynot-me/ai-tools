<template>
  <div class="mb-8">
    <!-- Loading -->
    <div v-if="pending" class="h-48 animate-pulse rounded-xl bg-gray-100"></div>

    <!-- Error / Disabled / Null -->
    <div v-else-if="error || !briefData" class="rounded-xl border border-gray-200 bg-gray-50 p-4 text-sm text-gray-500">
      <div class="flex items-center gap-2">
        <span class="text-lg">📋</span>
        <span>今日简报暂不可用</span>
      </div>
      <p class="mt-1 text-xs text-gray-400">完整新闻和项目列表如下</p>
    </div>

    <!-- Failed brief -->
    <div v-else-if="briefData.status === 'failed'" class="rounded-xl border border-amber-200 bg-amber-50 p-4 text-sm text-amber-700">
      <div class="flex items-center gap-2">
        <span class="text-lg">📋</span>
        <span class="font-medium">今日简报生成失败</span>
      </div>
      <p class="mt-1 text-xs text-amber-500">正在重试中，完整列表如下</p>
    </div>

    <!-- Generating -->
    <div v-else-if="briefData.status === 'generating'" class="rounded-xl border border-blue-200 bg-blue-50 p-4 text-sm text-blue-700">
      <div class="flex items-center gap-2">
        <span class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-blue-500 border-t-transparent"></span>
        <span class="font-medium">简报生成中...</span>
      </div>
    </div>

    <!-- Success — card layout -->
    <div v-else-if="sections" class="overflow-hidden rounded-xl border border-gray-200 bg-white shadow-sm">
      <div class="border-b border-gray-100 bg-gradient-to-r from-primary-50 to-white px-5 py-3">
        <div class="flex items-center justify-between">
          <h3 class="flex items-center gap-2 text-base font-bold text-gray-900">
            <span>📋</span>
            <span>每日简报</span>
            <span class="rounded-full bg-primary-100 px-2 py-0.5 text-xs font-medium text-primary-700">{{ briefData.date }}</span>
          </h3>
          <NuxtLink to="/briefs" class="text-xs font-medium text-primary-600 hover:text-primary-700">
            历史简报 &raquo;
          </NuxtLink>
        </div>
      </div>
      <div class="grid grid-cols-1 gap-4 p-5 md:grid-cols-2">
        <SectionCard v-for="section in sections" :key="section.type" :section="section" />
        <div class="md:col-span-2">
          <SummaryBar :sections="sections" />
        </div>
      </div>
      <div class="border-t border-gray-100 bg-gray-50 px-5 py-2 text-xs text-gray-400">
        今日共 {{ stats?.today_news_count ?? 0 }} 条新闻，{{ stats?.today_projects_count ?? 0 }} 个项目。
        <NuxtLink to="/news" class="text-primary-600 hover:text-primary-700">查看完整列表 &raquo;</NuxtLink>
      </div>
    </div>

    <!-- Success — prose fallback (old format or unparseable) -->
    <div v-else class="overflow-hidden rounded-xl border border-gray-200 bg-white shadow-sm">
      <div class="border-b border-gray-100 bg-gradient-to-r from-primary-50 to-white px-5 py-3">
        <div class="flex items-center justify-between">
          <h3 class="flex items-center gap-2 text-base font-bold text-gray-900">
            <span>📋</span>
            <span>每日简报</span>
            <span class="rounded-full bg-primary-100 px-2 py-0.5 text-xs font-medium text-primary-700">{{ briefData.date }}</span>
          </h3>
          <NuxtLink to="/briefs" class="text-xs font-medium text-primary-600 hover:text-primary-700">
            历史简报 &raquo;
          </NuxtLink>
        </div>
      </div>
      <div class="prose prose-sm max-w-none px-5 py-4 text-gray-700" v-html="renderedContent"></div>
      <div class="border-t border-gray-100 bg-gray-50 px-5 py-2 text-xs text-gray-400">
        今日共 {{ stats?.today_news_count ?? 0 }} 条新闻，{{ stats?.today_projects_count ?? 0 }} 个项目。
        <NuxtLink to="/news" class="text-primary-600 hover:text-primary-700">查看完整列表 &raquo;</NuxtLink>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { marked } from 'marked'
import DOMPurify from 'isomorphic-dompurify'
import { useAsyncData } from 'nuxt/app'
import { useBrief } from '~/composables/useBrief'
import type { Brief, Stats } from '~/types'
import { parseBrief } from '~/utils/brief-parser'

defineProps<{
  stats: Stats | null
}>()

const { getBriefToday } = useBrief()
const { data: briefResponse, pending, error } = await useAsyncData('brief-today', () =>
  getBriefToday().then(r => r.data)
)

const briefData = computed<Brief | null>(() => briefResponse.value?.data ?? null)

const sections = computed(() => {
  if (!briefData.value?.content) return null
  return parseBrief(briefData.value.content)
})

const renderedContent = computed(() => {
  if (!briefData.value?.content) return ''
  const html = marked(briefData.value.content, { breaks: true }) as string
  return DOMPurify.sanitize(html).replace(/<a(?=\s)/gi, '<a target="_blank" rel="noopener noreferrer"')
})
</script>
