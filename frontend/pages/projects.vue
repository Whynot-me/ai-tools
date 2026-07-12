<template>
  <div class="mx-auto max-w-7xl px-4 py-8">
    <h1 class="text-2xl font-bold text-gray-900 mb-6">GitHub 热门项目</h1>

    <!-- Language Filter Loading -->
    <div v-if="langPending" class="mb-6 h-10 w-96 animate-pulse rounded-lg bg-gray-100"></div>
    <div v-else>
      <LanguageFilter
        v-model="selectedLanguage"
        :languages="languages"
      />
    </div>

    <!-- Loading State -->
    <div v-if="pending" class="grid gap-4 sm:grid-cols-2">
      <div v-for="i in 6" :key="i" class="h-36 animate-pulse rounded-xl bg-gray-100"></div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="rounded-xl border border-red-200 bg-red-50 p-6 text-center">
      <p class="text-red-600">加载项目列表失败</p>
      <button class="mt-3 text-sm text-primary-600 hover:text-primary-700 font-medium" @click="refresh()">
        点击重试
      </button>
    </div>

    <!-- Empty State -->
    <div v-else-if="!data?.items.length" class="rounded-xl border border-gray-200 bg-white p-12 text-center">
      <p class="text-gray-400">暂无项目数据</p>
      <p v-if="selectedLanguage" class="mt-1 text-sm text-gray-400">
        没有 {{ selectedLanguage }} 相关的项目，试试其他语言
      </p>
      <p v-else class="mt-1 text-sm text-gray-400">等待数据采集后刷新页面</p>
    </div>

    <!-- Project Grid -->
    <div v-else class="grid gap-4 sm:grid-cols-2">
      <ProjectCard
        v-for="project in data.items"
        :key="project.id"
        :project="project"
      />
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
const selectedLanguage = ref('')

// Load languages list
const { data: languages, pending: langPending } = await useAsyncData('langs', () => api.getLanguages().then(r => r.data), { default: () => [] })

const { data, pending, error, refresh } = await useAsyncData(
  () => `projects-${page.value}-${selectedLanguage.value}`,
  () => api.getProjects({
    page: page.value,
    page_size: 12,
    language: selectedLanguage.value || undefined,
  }).then(r => r.data),
  { watch: [page, selectedLanguage] },
)
</script>
