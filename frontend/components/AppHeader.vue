<template>
  <header class="sticky top-0 z-50 border-b border-gray-200 bg-white/80 backdrop-blur-md">
    <div class="mx-auto flex h-16 max-w-7xl items-center justify-between px-4">
      <NuxtLink to="/" class="flex items-center gap-2 text-xl font-bold text-gray-900 hover:text-primary-600 transition-colors">
        <span class="inline-flex items-center justify-center w-8 h-8 rounded-lg bg-primary-600 text-white text-sm font-bold">AI</span>
        <span class="hidden sm:inline">Daily</span>
      </NuxtLink>

      <nav class="flex items-center gap-1">
        <NuxtLink
          v-for="item in navItems"
          :key="item.path"
          :to="item.path"
          class="px-3 py-2 rounded-lg text-sm font-medium transition-colors"
          :class="isActive(item.path)
            ? 'bg-primary-50 text-primary-700'
            : 'text-gray-600 hover:bg-gray-100 hover:text-gray-900'"
        >
          {{ item.label }}
        </NuxtLink>
      </nav>
    </div>
  </header>
</template>

<script setup lang="ts">
import { useRoute } from 'nuxt/app'

const route = useRoute()

const navItems = [
  { path: '/', label: '首页' },
  { path: '/briefs', label: '每日简报' },
  { path: '/news', label: '新闻' },
  { path: '/projects', label: '项目' },
]

function isActive(path: string) {
  if (path === '/') return route.path === '/'
  return route.path.startsWith(path)
}
</script>
