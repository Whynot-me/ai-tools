<template>
  <div class="mx-auto max-w-3xl px-4 py-8">
    <!-- Loading -->
    <div v-if="pending" class="space-y-4">
      <div class="h-8 w-3/4 animate-pulse rounded bg-gray-100"></div>
      <div class="h-4 w-1/4 animate-pulse rounded bg-gray-100"></div>
      <div class="h-32 animate-pulse rounded bg-gray-100"></div>
    </div>

    <!-- Error -->
    <div v-else-if="error" class="text-center py-12">
      <p class="text-gray-400">新闻不存在或加载失败</p>
      <NuxtLink to="/news" class="mt-4 inline-block text-sm text-primary-600 hover:text-primary-700 font-medium">
        &laquo; 返回新闻列表
      </NuxtLink>
    </div>

    <!-- Content -->
    <template v-else-if="article">
      <NuxtLink to="/news" class="inline-flex items-center gap-1 text-sm text-gray-500 hover:text-gray-700 mb-6">
        <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 12H5m7-7l-7 7 7 7" />
        </svg>
        返回新闻列表
      </NuxtLink>

      <article>
        <h1 class="text-2xl font-bold text-gray-900">{{ article.title }}</h1>
        <div class="mt-3 flex items-center gap-3 text-sm text-gray-500">
          <span class="inline-flex items-center gap-1 rounded-full bg-gray-100 px-2.5 py-0.5 font-medium text-gray-600">
            {{ article.source_name }}
          </span>
          <span>{{ formatDate(article.published_at) }}</span>
        </div>
        <div class="mt-6 border-t border-gray-100 pt-6">
          <p class="text-base leading-relaxed text-gray-700">{{ article.summary }}</p>
        </div>
        <div class="mt-8">
          <a
            :href="article.url"
            target="_blank"
            rel="noopener noreferrer"
            class="inline-flex items-center gap-2 rounded-lg bg-primary-600 px-5 py-2.5 text-sm font-medium text-white hover:bg-primary-700 transition-colors"
          >
            阅读原文
            <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 6H6a2 2 0 00-2 2v10a2 2 0 002 2h10a2 2 0 002-2v-4M14 4h6m0 0v6m0-6L10 14" />
            </svg>
          </a>
        </div>
      </article>
    </template>
  </div>
</template>

<script setup lang="ts">
import type { Article } from '~/types'

const api = useApi()
const route = useRoute()
const id = computed(() => Number(route.params.id))

const { data: article, pending, error } = await useAsyncData(
  `news-detail-${id.value}`,
  () => api.getNewsDetail(id.value).then(r => r.data),
)

function formatDate(iso: string) {
  return new Date(iso).toLocaleString('zh-CN', {
    year: 'numeric', month: 'long', day: 'numeric',
    hour: '2-digit', minute: '2-digit',
  })
}
</script>
