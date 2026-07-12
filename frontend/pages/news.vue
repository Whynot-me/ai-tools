<template>
  <div class="mx-auto max-w-4xl px-4 py-8">
    <h1 class="text-2xl font-bold text-gray-900 mb-6">AI 新闻</h1>

    <!-- Source Filter -->
    <div class="mb-6 flex flex-wrap items-center gap-2">
      <button
        v-for="s in sources"
        :key="s.value"
        :class="selectedSource === s.value ? 'source-btn active' : 'source-btn'"
        @click="selectedSource = s.value; page = 1"
      >
        {{ s.label }}
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="pending" class="space-y-3">
      <div v-for="i in 5" :key="i" class="h-28 animate-pulse rounded-xl bg-gray-100"></div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="rounded-xl border border-red-200 bg-red-50 p-6 text-center">
      <p class="text-red-600">加载新闻列表失败</p>
      <button class="mt-3 text-sm text-primary-600 hover:text-primary-700 font-medium" @click="refresh()">
        点击重试
      </button>
    </div>

    <!-- Empty State -->
    <div v-else-if="!data?.items.length" class="rounded-xl border border-gray-200 bg-white p-12 text-center">
      <p class="text-gray-400">暂无新闻</p>
      <p class="mt-1 text-sm text-gray-400">等待数据采集后刷新页面</p>
    </div>

    <!-- News List -->
    <div v-else class="space-y-3">
      <NewsCard v-for="article in data.items" :key="article.id" :article="article" />
    </div>

    <!-- Pagination -->
    <div class="mt-8 flex justify-center">
      <UiPagination
        v-if="data"
        :page="data.page"
        :total-pages="Math.ceil(data.total / data.page_size)"
        @update:page="page = $event"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
const api = useApi()
const page = ref(1)
const selectedSource = ref('')

const sources = [
  { label: '全部', value: '' },
  { label: 'NewsAPI', value: 'newsapi' },
  { label: 'Hacker News', value: 'hackernews' },
  { label: 'ArXiv', value: 'arxiv' },
]

const { data, pending, error, refresh } = await useAsyncData(
  () => `news-${page.value}-${selectedSource.value}`,
  () => api.getNews({ page: page.value, page_size: 15, source: selectedSource.value || undefined }).then(r => r.data),
  { watch: [page, selectedSource] },
)
</script>

<style scoped>
.source-btn {
  @apply px-3 py-1.5 rounded-lg text-sm font-medium transition-colors
         border border-gray-200 bg-white text-gray-600
         hover:bg-gray-50 hover:border-gray-300;
}
.source-btn.active {
  @apply bg-primary-50 text-primary-700 border-primary-200;
}
</style>
