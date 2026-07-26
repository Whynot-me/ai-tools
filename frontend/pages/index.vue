<template>
  <div class="mx-auto max-w-7xl px-4 py-8">
    <!-- Daily Brief -->
    <BriefCard :stats="stats ?? null" />

    <!-- Stats -->
    <div v-if="pending" class="mb-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <div v-for="i in 4" :key="i" class="h-24 animate-pulse rounded-xl bg-gray-100"></div>
    </div>
    <div v-else-if="statsError" class="mb-8 rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-600">
      加载统计数据失败
    </div>
    <div v-else class="mb-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <StatCard label="今日新闻" :value="stats?.today_news_count ?? 0" icon="news" color="primary" />
      <StatCard label="今日项目" :value="stats?.today_projects_count ?? 0" icon="project" color="green" />
      <StatCard label="累计收录" :value="stats?.total_news_count ?? 0" icon="clock" color="amber" />
      <StatCard label="最近采集" :value="collectStatusText" icon="check" :color="collectStatusColor" />
    </div>

    <!-- Latest News -->
    <section class="mb-10">
      <div class="mb-4 flex items-center justify-between">
        <h2 class="text-lg font-bold text-gray-900">最新新闻</h2>
        <NuxtLink to="/news" class="text-sm text-primary-600 hover:text-primary-700 font-medium">
          查看全部 &raquo;
        </NuxtLink>
      </div>
      <div v-if="newsPending" class="space-y-3">
        <div v-for="i in 5" :key="i" class="h-28 animate-pulse rounded-xl bg-gray-100"></div>
      </div>
      <div v-else-if="newsError" class="rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-600">
        加载新闻列表失败
      </div>
      <div v-else class="space-y-3">
        <NewsCard v-for="article in newsItems" :key="article.id" :article="article" />
      </div>
    </section>

    <!-- Top Projects -->
    <section>
      <div class="mb-4 flex items-center justify-between">
        <h2 class="text-lg font-bold text-gray-900">热门项目</h2>
        <NuxtLink to="/projects" class="text-sm text-primary-600 hover:text-primary-700 font-medium">
          查看全部 &raquo;
        </NuxtLink>
      </div>
      <div v-if="projPending" class="grid gap-4 sm:grid-cols-2">
        <div v-for="i in 4" :key="i" class="h-36 animate-pulse rounded-xl bg-gray-100"></div>
      </div>
      <div v-else-if="projError" class="rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-600">
        加载项目列表失败
      </div>
      <div v-else class="grid gap-4 sm:grid-cols-2">
        <ProjectCard v-for="project in projItems" :key="project.id" :project="project" />
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
const api = useApi()

// Stats
const { data: stats, pending, error: statsError } = await useAsyncData('home-stats', () => api.getStats().then(r => r.data))
const collectStatusText = computed(() => {
  if (!stats.value?.last_collect_time) return '未采集'
  const status = stats.value.last_collect_status
  if (status === 'completed') return '已完成'
  if (status === 'running') return '采集中'
  if (status === 'partial') return '部分失败'
  if (status === 'failed') return '采集失败'
  return '未知'
})
const collectStatusColor = computed(() => {
  const status = stats.value?.last_collect_status
  if (status === 'completed') return 'green' as const
  if (status === 'running') return 'blue' as const
  return 'amber' as const
})

// Latest news
const { data: newsData, pending: newsPending, error: newsError } = await useAsyncData('home-news', () => api.getNews({ page: 1, page_size: 5 }).then(r => r.data))
const newsItems = computed(() => newsData.value?.items ?? [])

// Top projects
const { data: projData, pending: projPending, error: projError } = await useAsyncData('home-projects', () => api.getProjects({ page: 1, page_size: 4 }).then(r => r.data))
const projItems = computed(() => projData.value?.items ?? [])
</script>
