<template>
  <div class="mx-auto max-w-4xl px-4 py-8">
    <div class="mb-4 flex items-center gap-2 text-sm text-gray-500">
      <NuxtLink to="/briefs" class="text-primary-600 hover:text-primary-700">每日简报</NuxtLink>
      <span>/</span>
      <span>{{ date }}</span>
    </div>

    <div v-if="pending" class="h-64 animate-pulse rounded-xl bg-gray-100"></div>

    <div v-else-if="error || !briefData" class="rounded-xl border border-gray-200 bg-gray-50 p-8 text-center text-sm text-gray-500">
      该日期暂无简报
    </div>

    <div v-else>
      <div class="mb-4 flex items-center justify-between">
        <h1 class="text-2xl font-bold text-gray-900">
          简报 · {{ briefData.date }}
        </h1>
        <span
          class="rounded-full px-3 py-1 text-sm font-medium"
          :class="briefData.status === 'succeeded' ? 'bg-green-100 text-green-700' : briefData.status === 'generating' ? 'bg-blue-100 text-blue-700' : 'bg-red-100 text-red-700'"
        >
          {{ briefData.status === 'succeeded' ? '已生成' : briefData.status === 'generating' ? '生成中' : '生成失败' }}
        </span>
      </div>

      <div v-if="briefData.status === 'generating'" class="rounded-xl border border-blue-200 bg-blue-50 p-4 text-sm text-blue-700">
        简报正在生成中，请稍后刷新查看...
      </div>

      <div v-else-if="briefData.status === 'failed'" class="mb-4 rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-600">
        简报生成失败: {{ briefData.error_message || '未知错误' }}
      </div>

      <div v-else-if="sections" class="space-y-4">
        <SectionCard v-for="section in sections" :key="section.type" :section="section" />
        <SummaryBar :sections="sections" />
      </div>

      <div
        v-else
        class="prose prose-sm max-w-none rounded-xl border border-gray-200 bg-white p-6"
        v-html="renderedContent"
      ></div>

      <p v-if="briefData.generated_at" class="mt-4 text-xs text-gray-400">
        生成时间: {{ new Date(briefData.generated_at).toLocaleString('zh-CN') }}
        · 模型: {{ briefData.llm_provider }}
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { marked } from 'marked'
import DOMPurify from 'isomorphic-dompurify'
import { useRoute, useAsyncData } from 'nuxt/app'
import { useBrief } from '~/composables/useBrief'
import type { Brief } from '~/types'
import { parseBrief } from '~/utils/brief-parser'

const route = useRoute()
const date = computed(() => (route.params.date as string) || '')

const { getBriefsByDate } = useBrief()
const { data: response, pending, error } = await useAsyncData(`brief-detail-${date.value}`, () =>
  getBriefsByDate(date.value).then(r => r.data)
)
const briefData = computed<Brief | null>(() => response.value?.data ?? null)

const sections = computed(() => {
  if (!briefData.value?.content) return null
  return parseBrief(briefData.value.content)
})

const renderedContent = computed(() => {
  if (!briefData.value?.content) return ''
  // LLM output is untrusted: sanitize the rendered markdown HTML before v-html
  // to strip <script>, event-handler attributes, and other XSS vectors.
  const html = marked(briefData.value.content, { breaks: true }) as string
  // Open all links in a new tab — external content should not navigate away
  return DOMPurify.sanitize(html).replace(/<a(?=\s)/gi, '<a target="_blank" rel="noopener noreferrer"')
})
</script>
