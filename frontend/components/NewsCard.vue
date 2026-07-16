<template>
  <a
    :href="article.url"
    target="_blank"
    rel="noopener noreferrer"
    class="group block rounded-xl border border-gray-200 bg-white p-5 transition-all hover:border-primary-200 hover:shadow-md"
  >
    <div class="flex items-start justify-between gap-4">
      <div class="flex-1 min-w-0">
        <h3 class="text-base font-semibold text-gray-900 group-hover:text-primary-600 transition-colors line-clamp-2">
          {{ article.title }}
        </h3>
        <p class="mt-2 text-sm text-gray-500 line-clamp-2">{{ article.summary }}</p>
        <div class="mt-3 flex items-center gap-3 text-xs text-gray-400">
          <span class="inline-flex items-center gap-1 rounded-full bg-gray-100 px-2 py-0.5 font-medium text-gray-600">
            {{ article.source_name }}
          </span>
          <span>{{ formatTime(article.published_at) }}</span>
        </div>
      </div>
      <div class="shrink-0 text-primary-400 opacity-0 group-hover:opacity-100 transition-opacity">
        <svg class="h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
        </svg>
      </div>
    </div>
  </a>
</template>

<script setup lang="ts">
import type { Article } from '~/types'

const props = defineProps<{
  article: Article
}>()

function formatTime(iso: string) {
  const date = new Date(iso)
  const now = new Date()
  const diff = now.getTime() - date.getTime()
  const hours = Math.floor(diff / 3600000)
  if (hours < 1) return '刚刚'
  if (hours < 24) return `${hours} 小时前`
  const days = Math.floor(hours / 24)
  if (days < 7) return `${days} 天前`
  return date.toLocaleDateString('zh-CN')
}
</script>
